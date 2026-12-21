package core

import (
	"github.com/google/uuid"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) CreateWorkspace(ownerID, name string) (*Workspace, error) {
	oid, err := uuid.Parse(ownerID)
	if err != nil {
		return nil, err
	}
	w := &Workspace{
		ID:      uuid.New(),
		OwnerID: oid,
		Name:    name,
	}
	if err := s.repo.CreateWorkspace(w); err != nil {
		return nil, err
	}
	return w, nil
}

func (s *Service) ListWorkspaces(ownerID string) ([]Workspace, error) {
	return s.repo.ListWorkspacesByOwner(ownerID)
}

func (s *Service) UpdateWorkspace(id, ownerID, name string) (*Workspace, error) {
	return s.repo.UpdateWorkspace(id, ownerID, name)
}

func (s *Service) DeleteWorkspace(id, ownerID string) error {
	return s.repo.DeleteWorkspace(id, ownerID)
}

func (s *Service) CreateStyleRule(workspaceID, ruleName, prompt string) (*StyleRule, error) {
	wsID, err := uuid.Parse(workspaceID)
	if err != nil {
		return nil, err
	}
	rule := &StyleRule{
		ID:          uuid.New(),
		WorkspaceID: wsID,
		RuleName:    ruleName,
		Prompt:      prompt,
		IsActive:    true,
	}
	if err := s.repo.CreateStyleRule(rule); err != nil {
		return nil, err
	}
	return rule, nil
}

func (s *Service) ListStyleRules(workspaceID string) ([]StyleRule, error) {
	return s.repo.ListActiveStyleRules(workspaceID)
}

func (s *Service) CreatePreset(workspaceID, name, aspectRatio string, burnSub bool, minSec, maxSec int) (*Preset, error) {
	wsID, err := uuid.Parse(workspaceID)
	if err != nil {
		return nil, err
	}
	if aspectRatio == "" {
		aspectRatio = "9:16"
	}
	p := &Preset{
		ID:          uuid.New(),
		WorkspaceID: wsID,
		Name:        name,
		AspectRatio: aspectRatio,
		BurnSub:     burnSub,
		MinSec:      minSec,
		MaxSec:      maxSec,
	}
	if err := s.repo.CreatePreset(p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *Service) ListPresets(workspaceID string) ([]Preset, error) {
	return s.repo.ListPresets(workspaceID)
}

func (s *Service) UpdatePreset(id, name, aspectRatio string, burnSub bool, minSec, maxSec int) (*Preset, error) {
	return s.repo.UpdatePreset(id, name, aspectRatio, burnSub, minSec, maxSec)
}

func (s *Service) DeletePreset(id string) error {
	return s.repo.DeletePreset(id)
}

func (s *Service) ActivatePreset(id string) error {
	return s.repo.ActivatePreset(id)
}

func (s *Service) UpdateStyleRule(id, ruleName, prompt string) (*StyleRule, error) {
	return s.repo.UpdateStyleRule(id, ruleName, prompt)
}

func (s *Service) DeleteStyleRule(id string) error {
	return s.repo.DeleteStyleRule(id)
}

func (s *Service) ListLanguages() ([]Language, error) {
	return s.repo.ListLanguages()
}

func (s *Service) CreateLanguage(code, label string) (*Language, error) {
	l := &Language{ID: uuid.New(), Code: code, Label: label}
	if err := s.repo.CreateLanguage(l); err != nil {
		return nil, err
	}
	return l, nil
}

func (s *Service) UpdateLanguage(id, code, label string) (*Language, error) {
	return s.repo.UpdateLanguage(id, code, label)
}

func (s *Service) DeleteLanguage(id string) error {
	return s.repo.DeleteLanguage(id)
}

func (s *Service) GetAIConfig(workspaceID string) (*AIConfig, error) {
	return s.repo.GetAIConfig(workspaceID)
}

func (s *Service) ListAIConfigs(workspaceID string) ([]AIConfig, error) {
	return s.repo.ListAIConfigs(workspaceID)
}

func (s *Service) CreateAIConfig(workspaceID, provider, model, apiKey, baseURL string) (*AIConfig, error) {
	wsID, err := uuid.Parse(workspaceID)
	if err != nil {
		return nil, err
	}
	cfg := &AIConfig{
		ID:          uuid.New(),
		WorkspaceID: wsID,
		Provider:    provider,
		Model:       model,
		APIKey:      apiKey,
		BaseURL:     baseURL,
	}
	if err := s.repo.CreateAIConfig(cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}

func (s *Service) ActivateAIConfig(id string) error {
	return s.repo.ActivateAIConfig(id)
}

func (s *Service) DeleteAIConfig(id string) error {
	return s.repo.DeleteAIConfig(id)
}

func (s *Service) GetBranding(workspaceID string) (*BrandingConfig, error) {
	return s.repo.GetBranding(workspaceID)
}

func (s *Service) ListBrandings(workspaceID string) ([]BrandingConfig, error) {
	return s.repo.ListBrandings(workspaceID)
}

func (s *Service) CreateBranding(workspaceID, watermarkText, logoPath string) (*BrandingConfig, error) {
	wsID, err := uuid.Parse(workspaceID)
	if err != nil {
		return nil, err
	}
	b := &BrandingConfig{
		ID:            uuid.New(),
		WorkspaceID:   wsID,
		Enabled:       false,
		WatermarkText: watermarkText,
		LogoPath:      logoPath,
	}
	if err := s.repo.CreateBranding(b); err != nil {
		return nil, err
	}
	return b, nil
}

func (s *Service) ActivateBranding(id string) error {
	return s.repo.ActivateBranding(id)
}

func (s *Service) DeleteBranding(id string) error {
	return s.repo.DeleteBranding(id)
}

func (s *Service) UpdateBrandingLogo(id, logoPath string) error {
	return s.repo.UpdateBrandingLogo(id, logoPath)
}

func (s *Service) SaveBranding(workspaceID string, enabled bool, watermarkText, logoPath string) (*BrandingConfig, error) {
	wsID, err := uuid.Parse(workspaceID)
	if err != nil {
		return nil, err
	}
	b := &BrandingConfig{
		ID:            uuid.New(),
		WorkspaceID:   wsID,
		Enabled:       enabled,
		WatermarkText: watermarkText,
		LogoPath:      logoPath,
	}
	if err := s.repo.UpsertBranding(b); err != nil {
		return nil, err
	}
	return s.repo.GetBranding(workspaceID)
}

func (s *Service) SaveAIConfig(workspaceID, provider, model, apiKey, baseURL string) (*AIConfig, error) {
	wsID, err := uuid.Parse(workspaceID)
	if err != nil {
		return nil, err
	}
	cfg := &AIConfig{
		ID:          uuid.New(),
		WorkspaceID: wsID,
		Provider:    provider,
		Model:       model,
		APIKey:      apiKey,
		BaseURL:     baseURL,
	}
	if err := s.repo.UpsertAIConfig(cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}

func (s *Service) GetDashboardSummary(workspaceID string) (map[string]int64, error) {
	return s.repo.GetDashboardSummary(workspaceID)
}

func (s *Service) ListNotifications(userID string) ([]Notification, error) {
	return s.repo.ListNotifications(userID)
}

func (s *Service) MarkNotificationRead(id, userID string) error {
	return s.repo.MarkNotificationRead(id, userID)
}
