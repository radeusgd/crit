package session

import (
	"fmt"

	"github.com/tomasz-tomczyk/crit/internal/config"
)

// CLIReviewConfig holds parsed review CLI flags for RunReview.
type CLIReviewConfig struct {
	Files              []string
	Focus              *Focus
	OutputDir          string
	PlanDir            string
	NoOpen             bool
	OpenCmd            string
	Quiet              bool
	NoIntegrationCheck bool
	VCSOverride        string
	BaseBranch         string
	IgnorePatterns     []string
	SessionID          string
	Title              string
	// Listener flags the invoking CLI resolved (flag > env > config). They
	// are fallbacks when a dead-session revive has no registry entry to
	// take the listener from (e.g. entries cleaned after the daemon was
	// killed) — without them the revived daemon binds an ephemeral port
	// no caller can reach.
	Host      string
	Port      config.PortRange
	PublicURL string
}

var (
	ResolveServerConfigFn func(args []string) (*CLIReviewConfig, error)
	PreflightCheckFn      func(sc *CLIReviewConfig) string
)

// FocusKeyArgs returns daemon session key file args for PR/range focus.
func FocusKeyArgs(sc *CLIReviewConfig) []string {
	if sc == nil || sc.Focus == nil || sc.Focus.Kind != FocusRange {
		if sc == nil {
			return nil
		}
		return sc.Files
	}
	if sc.Focus.ChangeNumber > 0 {
		if sc.Focus.Forge == "gitlab" {
			return []string{MRFocusKey(sc.Focus.ChangeNumber, sc.Focus.RemoteBaseProject, sc.Focus.RemoteHost)}
		}
		return []string{PRFocusKey(sc.Focus.ChangeNumber, sc.Focus.RemoteBaseProject, sc.Focus.RemoteHost)}
	}
	return []string{fmt.Sprintf("range:%s..%s", sc.Focus.BaseSHA, sc.Focus.HeadSHA)}
}
