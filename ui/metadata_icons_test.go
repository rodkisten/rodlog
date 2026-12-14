package ui

import (
 "testing"
 "github.com/charmbracelet/x/ansi"
)

func TestMetadataGlyphs(t *testing.T) {
 for _, icon := range []MetadataIcon{IconFile, IconDirectory, IconBranch, IconCommit, IconPackage, IconDuration, IconNetwork, IconCache, IconDownload, IconUpload, IconProcess, IconSize} {
  if got := MetadataGlyph(icon,false); ansi.StringWidth(got) != 1 { t.Fatalf("%s: %q",icon,got) }
  for _, r := range MetadataGlyph(icon,true) { if r > 127 { t.Fatalf("non ASCII: %s",icon) } }
  if MetadataGlyph(icon,true)=="" { t.Fatal("missing fallback") }
 }
}
