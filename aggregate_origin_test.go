package rodlog

import (
 "testing"
)

func TestWorkspaceProgressPrefix(t *testing.T) {
 for _, input := range []string{
  "@orb/api:build: Compiling server",
  "@orb/web:build: Building client",
  "core: Installing dependency",
 } {
  parts := workspaceProgressPrefix.FindStringSubmatch(input)
  if len(parts) != 3 || !progressPattern.MatchString(parts[2]) {
   t.Errorf("unrecognized origin: %q", input)
  }
 }
}
