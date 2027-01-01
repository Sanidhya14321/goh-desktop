package main

import (
	"errors"
	"path/filepath"

	"github.com/GoHarness-dev/goh-desktop/internal/desktop"
)

func (s *Service) Versions() (desktop.Versions, error) { return s.host.Versions() }
func (s *Service) RecentProjects() []string            { return s.host.RecentProjects() }

func (s *Service) PickProject() (string, error) {
	dir, err := s.app.Dialog.OpenFile().AttachToWindow(s.window).CanChooseFiles(false).CanChooseDirectories(true).SetTitle("Choose a project folder").PromptForSingleSelection()
	if err != nil || dir == "" {
		return dir, err
	}
	return dir, nil
}
func (s *Service) PickContextFiles(session desktop.Session) ([]string, error) {
	paths, err := s.app.Dialog.OpenFile().AttachToWindow(s.window).CanChooseFiles(true).CanChooseDirectories(false).
		SetTitle("Attach project files").SetDirectory(session.Project).PromptForMultipleSelection()
	if err != nil || len(paths) == 0 {
		return nil, err
	}
	return desktop.FileReferences(session.Project, paths)
}

func (s *Service) ProjectAccess(path string) (desktop.ProjectAccess, error) {
	return s.host.ProjectAccess(path)
}
func (s *Service) TrustedProjects() []string      { return s.host.TrustedProjects() }
func (s *Service) TrustProject(path string) error { return s.host.TrustProject(path) }
func (s *Service) RevokeTrust(path string) error  { return s.host.RevokeTrust(path) }

func (s *Service) SelectProject(dir string) (string, error)       { return s.host.SelectProject(dir) }
func (s *Service) Sessions(dir string) ([]desktop.Session, error) { return s.host.Sessions(dir) }
func (s *Service) Create(dir string) (desktop.Session, error)     { return s.host.Create(dir) }
func (s *Service) ImportSession(project string) (*desktop.Session, error) {
	archive, err := s.app.Dialog.OpenFile().AttachToWindow(s.window).CanChooseFiles(true).CanChooseDirectories(false).
		SetTitle("Import session into "+filepath.Base(project)).AddFilter("GoHarness session archive", "*.json").PromptForSingleSelection()
	if err != nil || archive == "" {
		return nil, err
	}
	session, err := s.host.ImportSession(project, archive)
	if err != nil {
		return nil, err
	}
	return &session, nil
}
func (s *Service) ForkSession(source desktop.Session) (desktop.Session, error) {
	return s.host.ForkSession(source)
}
func (s *Service) Preview(session desktop.Session) (desktop.SessionPreview, error) {
	return s.host.Preview(session)
}
func (s *Service) History(session desktop.Session) (desktop.History, error) {
	return s.host.History(session)
}
func (s *Service) Start(session desktop.Session, prompt string, acknowledge bool, mode desktop.RunMode) error {
	return s.host.Start(session, prompt, acknowledge, mode)
}
func (s *Service) Answer(session desktop.Session, input string, reply desktop.Reply) error {
	return s.host.Answer(session, input, reply)
}
func (s *Service) Cancel(session desktop.Session) error { return s.host.Cancel(session) }
func (s *Service) Steer(session desktop.Session, text string) error {
	return s.host.Steer(session, text)
}

func (s *Service) ProviderStatus() (desktop.ProviderStatus, error) { return s.host.ProviderStatus() }
func (s *Service) SaveProvider(provider desktop.Provider) error    { return s.host.SaveProvider(provider) }
func (s *Service) Login(switchAccount bool) error {
	var openError error
	err := s.host.Login(switchAccount, func(url string) {
		s.app.Event.Emit("provider:auth-url", url)
		openError = s.app.Browser.OpenURL(url)
	})
	if err != nil && openError != nil {
		return errors.Join(err, errors.New("copy the authorization URL if your browser did not open"))
	}
	return err
}
func (s *Service) CancelLogin() { s.host.CancelLogin() }

func (s *Service) Workspace() (desktop.Workspace, error)       { return s.host.Workspace() }
func (s *Service) SaveWorkspace(state desktop.Workspace) error { return s.host.SaveWorkspace(state) }
func (s *Service) ForgetProject(project string) error          { return s.host.ForgetProject(project) }
func (s *Service) Shells() []desktop.Shell                     { return desktop.AvailableShells() }
func (s *Service) OpenTerminal(id, project, shell string, cols, rows int) (desktop.Shell, error) {
	return s.terminals.Start(id, project, shell, cols, rows)
}
func (s *Service) WriteTerminal(id, text string) error { return s.terminals.Write(id, text) }
func (s *Service) ResizeTerminal(id string, cols, rows int) error {
	return s.terminals.Resize(id, cols, rows)
}
func (s *Service) CloseTerminal(id string) error { return s.terminals.Close(id) }

func (s *Service) ExportSession(session desktop.Session, format string, includeTools bool) (string, error) {
	var extension, title string
	switch format {
	case "markdown":
		extension, title = "md", "Markdown transcript"
	case "html":
		extension, title = "html", "HTML transcript"
	case "json":
		extension, title = "json", "GoHarness session archive"
	default:
		return "", errors.New("choose Markdown, HTML, or a portable GoHarness archive")
	}
	path, err := s.app.Dialog.SaveFile().AttachToWindow(s.window).SetFilename("goh-session."+extension).
		AddFilter(title, "*."+extension).SetButtonText("Export").PromptForSingleSelection()
	if err != nil || path == "" {
		return path, err
	}
	if err := s.host.Export(session, format, includeTools, path); err != nil {
		return "", err
	}
	return path, nil
}
