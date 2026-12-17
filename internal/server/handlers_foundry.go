package server

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/daknoblo/vacationplanner/internal/ai"
	"github.com/daknoblo/vacationplanner/internal/foundry"
	"github.com/daknoblo/vacationplanner/internal/i18n"
)

type foundryConnection interface {
	ai.FoundryBackend
	Refresh(context.Context) error
	Snapshots(context.Context) ([]foundry.Snapshot, error)
}

type foundrySettingsView struct {
	Deployment     string
	SelectedValue  string
	Choices        []foundry.Deployment
	SelectionValid bool
	Pending        bool
	SelectionError string
	Catalogs       []foundry.Snapshot
	ProbeStatus    string
	ProbeError     string
	ProbeAt        string
	ActionError    string
}

type foundryProbeResult struct {
	Target string    `json:"target"`
	At     time.Time `json:"at"`
	Error  string    `json:"error,omitempty"`
}

// StartAIDiscovery refreshes metadata once without blocking HTTP startup.
// The returned function cancels and joins the work before the store is closed.
func (s *Server) StartAIDiscovery(ctx context.Context) func() {
	if s.foundry == nil {
		return func() {}
	}
	ctx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	s.aiDiscoveries.Add(1)
	go func() {
		defer close(done)
		defer s.aiDiscoveries.Add(-1)
		if err := s.foundry.Refresh(ctx); err != nil {
			s.log.Warn("startup AI discovery failed", "err", err)
		}
		s.qualifyFoundrySelection(ctx)
	}()
	return func() {
		cancel()
		<-done
	}
}

func (s *Server) foundrySettingKey(kind string) string {
	id := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(s.cfg.Azure.ResourceID), "/"))
	return fmt.Sprintf("ai.foundry.%s.%x", kind, sha256.Sum256([]byte(id)))
}

func (s *Server) foundryDeployment(settings map[string]string) string {
	return settings[s.foundrySettingKey("chat")]
}

// qualifyFoundrySelection upgrades a legacy bare deployment name to the
// account-qualified form once discovery can resolve it unambiguously. A name
// that cannot be resolved yet is left untouched.
func (s *Server) qualifyFoundrySelection(ctx context.Context) {
	select {
	case s.aiSelectionGate <- struct{}{}:
		defer func() { <-s.aiSelectionGate }()
	case <-ctx.Done():
		return
	}
	settings, err := s.settings(ctx)
	if err != nil {
		return
	}
	saved := s.foundryDeployment(settings)
	if saved == "" || strings.Contains(saved, "/") {
		return
	}
	target, err := s.foundry.ResolveChat(ctx, saved)
	if err != nil || target.Selection() == saved {
		return
	}
	if err := s.putSetting(ctx, s.foundrySettingKey("chat"), target.Selection()); err != nil {
		s.log.Warn("saving account-qualified AI deployment failed", "err", err)
	}
}

func chatTargetFingerprint(target foundry.Target) (string, error) {
	data, err := json.Marshal(target)
	if err != nil {
		return "", fmt.Errorf("encoding chat target: %w", err)
	}
	return fmt.Sprintf("%x", sha256.Sum256(data)), nil
}

func (s *Server) foundrySettings(ctx context.Context, settings map[string]string) (*foundrySettingsView, error) {
	if s.foundry == nil {
		return nil, nil
	}
	catalogs, err := s.foundry.Snapshots(ctx)
	if err != nil {
		return nil, err
	}
	view := &foundrySettingsView{
		Deployment: s.foundryDeployment(settings), Catalogs: catalogs,
		Pending:     s.aiDiscoveries.Load() > 0,
		ProbeStatus: "settings.foundry.not_checked",
	}
	view.SelectedValue = view.Deployment
	for _, catalog := range catalogs {
		for _, deployment := range catalog.Deployments {
			if deployment.ChatSupported {
				view.Choices = append(view.Choices, deployment)
			}
		}
	}
	if view.Deployment == "" {
		view.ProbeStatus = "settings.foundry.no_deployment"
		return view, nil
	}
	target, err := s.foundry.ResolveChat(ctx, view.Deployment)
	if err != nil {
		view.SelectionError = err.Error()
		return view, nil //nolint:nilerr // Invalid selections are shown in Settings, not hidden behind HTTP 500.
	}
	view.SelectionValid = true
	view.SelectedValue = target.Selection()
	fingerprint, err := chatTargetFingerprint(target)
	if err != nil {
		return nil, err
	}
	if raw := settings[s.foundrySettingKey("probe")]; raw != "" {
		var probe foundryProbeResult
		if err := json.Unmarshal([]byte(raw), &probe); err != nil {
			return nil, fmt.Errorf("reading saved AI probe: %w", err)
		}
		if probe.Target == fingerprint {
			view.ProbeAt = probe.At.UTC().Format(time.RFC3339)
			view.ProbeError = probe.Error
			view.ProbeStatus = "settings.foundry.reachable"
			if probe.Error != "" {
				view.ProbeStatus = "settings.foundry.failed"
			}
		}
	}
	return view, nil
}

func (s *Server) handleUpdateFoundrySettings(w http.ResponseWriter, r *http.Request) {
	if s.foundry == nil {
		s.formError(w, r, "#ai-settings-error", i18n.FromContext(r.Context()).T("settings.foundry.not_configured"))
		return
	}
	if err := r.ParseForm(); err != nil {
		s.formError(w, r, "#ai-settings-error", i18n.FromContext(r.Context()).T("settings.foundry.select_deployment"))
		return
	}
	if _, ok := r.PostForm["deployment"]; !ok {
		s.formError(w, r, "#ai-settings-error", i18n.FromContext(r.Context()).T("settings.foundry.select_deployment"))
		return
	}
	deployment := formStr(r, "deployment")
	if !maxLen(deployment, 512) {
		s.formError(w, r, "#ai-settings-error", i18n.FromContext(r.Context()).T("error.input_toolong"))
		return
	}
	if !s.acquireAISelection(w, r) {
		return
	}
	defer func() { <-s.aiSelectionGate }()
	settings, err := s.settings(r.Context())
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	changed := deployment != s.foundryDeployment(settings)
	var target foundry.Target
	if deployment != "" {
		target, err = s.foundry.ResolveChat(r.Context(), deployment)
		if err != nil {
			s.formError(w, r, "#ai-settings-error", i18n.FromContext(r.Context()).T("settings.foundry.selection_error")+": "+err.Error())
			return
		}
	}
	if err := s.putSetting(r.Context(), s.foundrySettingKey("chat"), deployment); err != nil {
		s.serverError(w, r, err)
		return
	}
	if changed && deployment != "" {
		if err := s.checkFoundryDeployment(r.Context(), target); err != nil {
			s.serverError(w, r, err)
			return
		}
	}
	s.foundrySettingsResponse(w, r, "")
}

func (s *Server) acquireAISelection(w http.ResponseWriter, r *http.Request) bool {
	select {
	case s.aiSelectionGate <- struct{}{}:
		return true
	case <-r.Context().Done():
		s.serverError(w, r, r.Context().Err())
		return false
	}
}

func (s *Server) handleFoundryDiscover(w http.ResponseWriter, r *http.Request) {
	if s.foundry == nil {
		s.formError(w, r, "#ai-settings-error", i18n.FromContext(r.Context()).T("settings.foundry.not_configured"))
		return
	}
	s.aiDiscoveries.Add(1)
	err := s.foundry.Refresh(r.Context())
	s.aiDiscoveries.Add(-1)
	s.qualifyFoundrySelection(r.Context())
	if err != nil {
		s.log.Warn("AI discovery failed", "err", err)
		s.foundryDiscoveryError(w, r, err)
		return
	}
	s.foundrySettingsResponse(w, r, "")
}

func (s *Server) foundryDiscoveryError(w http.ResponseWriter, r *http.Request, discoveryErr error) {
	message := i18n.FromContext(r.Context()).T("settings.foundry.discovery_error") + ": " + discoveryErr.Error()
	if !isHTMX(r) {
		s.formError(w, r, "#ai-settings-error", message)
		return
	}
	w.Header().Set("HX-Retarget", "#foundry-settings-panel")
	w.Header().Set("HX-Reswap", "outerHTML")
	s.foundrySettingsResponse(w, r, message)
}

func (s *Server) handleFoundryStatus(w http.ResponseWriter, r *http.Request) {
	if s.foundry == nil {
		s.formError(w, r, "#ai-settings-error", i18n.FromContext(r.Context()).T("settings.foundry.not_configured"))
		return
	}
	s.foundrySettingsResponse(w, r, "")
}

func (s *Server) foundrySettingsResponse(w http.ResponseWriter, r *http.Request, message string) {
	if !isHTMX(r) {
		s.redirectSettings(w, r)
		return
	}
	settings, err := s.store.GetSettings(r.Context())
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	view, err := s.foundrySettings(r.Context(), settings)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	view.ActionError = message
	if message != "" {
		w.WriteHeader(http.StatusUnprocessableEntity)
	}
	s.fragment(w, r, "foundry_settings", viewData{
		CSRFToken: csrfToken(r.Context()),
		Data:      map[string]any{"Foundry": view},
	})
}

func (s *Server) handleFoundryProbe(w http.ResponseWriter, r *http.Request) {
	loc := i18n.FromContext(r.Context())
	if s.foundry == nil {
		s.formError(w, r, "#ai-settings-error", loc.T("settings.foundry.not_configured"))
		return
	}
	if !s.acquireAISelection(w, r) {
		return
	}
	defer func() { <-s.aiSelectionGate }()
	settings, err := s.settings(r.Context())
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	deployment := s.foundryDeployment(settings)
	target, err := s.foundry.ResolveChat(r.Context(), deployment)
	if err != nil {
		s.formError(w, r, "#ai-settings-error", loc.T("settings.foundry.selection_error")+": "+err.Error())
		return
	}
	if err := s.checkFoundryDeployment(r.Context(), target); err != nil {
		s.serverError(w, r, err)
		return
	}
	s.foundrySettingsResponse(w, r, "")
}

func (s *Server) checkFoundryDeployment(ctx context.Context, target foundry.Target) error {
	fingerprint, err := chatTargetFingerprint(target)
	if err != nil {
		return err
	}
	probe := foundryProbeResult{Target: fingerprint, At: time.Now().UTC()}
	if err := s.ai.Probe(ctx, target); err != nil {
		probe.Error = err.Error()
		s.log.Warn("AI text probe failed", "err", err)
	}
	data, err := json.Marshal(probe)
	if err != nil {
		return err
	}
	return s.putSetting(ctx, s.foundrySettingKey("probe"), string(data))
}
