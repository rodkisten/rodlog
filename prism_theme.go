package rodlog

import "github.com/rodkisten/rodlog/ui"

// prismTerminal adapts existing theme configuration without introducing a second palette.
func prismTerminal(colors SemanticColors, color bool) ui.Terminal {
 return ui.Terminal{Color:color, Palette:ui.Palette{
  ui.Primary: semanticColor(colors.Info,"36"),
  ui.Info: semanticColor(colors.Info,"36"),
  ui.Success: semanticColor(colors.Success,"32"),
  ui.Warning: semanticColor(colors.Warning,"33"),
  ui.Error: semanticColor(colors.Error,"31"),
  ui.Border: semanticColor(colors.Muted,"37"),
  ui.Muted: semanticColor(colors.Muted,"37"),
  ui.Accent: semanticColor(colors.Code,"35"),
  ui.Location: semanticColor(colors.Location,"36"),
  ui.Flag: semanticColor(colors.Success,"32"),
 }}
}
