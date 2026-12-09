package rodlog

import "github.com/rodkisten/rodlog/ui"

// prismTerminal adapts existing theme configuration without introducing a second palette.
func prismTerminal(colors SemanticColors, color bool) ui.Terminal {
 return ui.Terminal{Color:color, Palette:ui.Palette{
  ui.Primary: colors.Style(RoleInfo),
  ui.Info: colors.Style(RoleInfo),
  ui.Success: colors.Style(RoleSuccess),
  ui.Warning: colors.Style(RoleWarning),
  ui.Error: colors.Style(RoleError),
  ui.Border: colors.Style(RoleBorder),
  ui.Muted: colors.Style(RoleBorder),
  ui.Accent: colors.Style(RoleCode),
  ui.Location: colors.Style(RoleLocation),
  ui.Flag: colors.Style(RoleSuccess),
 }}
}
