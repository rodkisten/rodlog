package rodlog

import "errors"

var ErrUnsafeReload = errors.New(
	"renderer is not at a safe reload boundary",
)

// ReloadState contains only the terminal context needed
// to initialize a replacement renderer.
//
// Recall memory remains owned by the session supervisor.
type ReloadState struct {
	ProjectDirectory string
	GitRemote        string
	CommitBase       string
	CommitRemoteSeen bool
	Partial          bool
	Styles           uint32
	PromptTail       [4]byte
}

// ReloadReady must be called by the serialized stream
// owner, never concurrently with TransformChunk.
func (s *TerminalStream) ReloadReady() bool {
	return s.Marker != "" &&
		!s.active &&
		!s.alternate &&
		s.state == 0 &&
		len(s.pending) == 0 &&
		len(s.semanticPending) == 0 &&
		s.stepLabel == ""
}

// ReloadCheckpoint snapshots terminal context without
// copying captured command output.
func (s *TerminalStream) ReloadCheckpoint() (
	ReloadState,
	error,
) {
	if !s.ReloadReady() {
		return ReloadState{}, ErrUnsafeReload
	}

	return ReloadState{
		ProjectDirectory: s.ProjectDirectory,
		GitRemote:        s.GitRemote,
		CommitBase:       s.commitBase,
		CommitRemoteSeen: s.commitRemoteSeen,
		Partial:          s.partial,
		Styles:           s.styles,
		PromptTail:       s.promptTail,
	}, nil
}

// RestoreReloadState initializes an idle replacement.
// The caller owns configuration and recall attachment.
func (s *TerminalStream) RestoreReloadState(
	state ReloadState,
) error {
	if !s.ReloadReady() {
		return ErrUnsafeReload
	}

	s.ProjectDirectory = state.ProjectDirectory
	s.GitRemote = state.GitRemote
	s.commitBase = state.CommitBase
	s.commitRemoteSeen = state.CommitRemoteSeen
	s.partial = state.Partial
	s.styles = state.Styles
	s.promptTail = state.PromptTail

	return nil
}
