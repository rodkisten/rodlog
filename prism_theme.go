package rodlog

import (
 "os"
 "github.com/rodkisten/rodlog/ui"
)

// prismTerminal adapts existing theme configuration without introducing a second palette.
func prismTerminal(colors SemanticColors, color bool) ui.Terminal {
 layout := os.Getenv("RODLOG_DATE_FORMAT")
 if layout == "" { layout = "dd/mm/yy" }
 return ui.Terminal{Color:color, DateLayout:layout, Palette:ui.Palette{
  ui.Primary: colors.Style(RoleInfo),
  ui.Info: colors.Style(RoleInfo),
  ui.Success: colors.Style(RoleSuccess),
  ui.Warning: colors.Style(RoleWarning),
  ui.Error: colors.Style(RoleError),
  ui.Border: colors.Style(RoleBorder),
  ui.Muted: colors.Style(RoleBorder),
  ui.Accent: colors.Style(RoleCode),
  ui.Location: colors.Style(RoleLocation),
  ui.Timestamp: colors.Style(RoleInfo),
  ui.Date: colors.Style(RoleInfo),
  ui.Duration: ui.Style(colors.Style(RoleCode), ui.Italic),
  ui.Version: colors.Style(RoleInfo),
  ui.AvailableVersion: ui.Style(colors.Style(RoleWarning), ui.Italic),
  ui.Size: colors.Style(RoleLocation),
  ui.Number: colors.Style(RoleInfo),
  ui.File: ui.Style(colors.Style(RoleLocation), ui.Underline),
  ui.URL: ui.Style(colors.Style(RoleLocation), ui.Underline),
  ui.PackageAdded: colors.Style(RoleSuccess),
  ui.PackageRemoved: colors.Style(RoleError),
  ui.PackageUpdated: colors.Style(RoleWarning),
  ui.Flag: colors.Style(RoleSuccess),
 }}
}
