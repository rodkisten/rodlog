package rodlog

import "github.com/rodkisten/rodlog/ui"

// prismOrigin maps the actual producer, not the enclosing script runtime.
func prismOrigin(tool Tool) ui.Origin {
 switch tool {
 case GoCompiler:return ui.Go
 case Rust:return ui.Rust
 case TypeScript:return ui.TSC
 case PNPM:return ui.PNPM
 case NPM:return ui.NPM
 case Docker:return ui.Docker
 case Vitest:return ui.Vitest
 case NodeTest:return ui.NodeJS
 case GCloud:return ui.Origin("GCLOUD")
 case Wrangler:return ui.Origin("CF")
 case Tool("python"):return ui.Python
 case Tool("shell"):return ui.Shell
 case Tool("orb"):return ui.Orb
 default:return ui.Generic
 }
}

// prismEventOrigin prefers an explicitly attributed diagnostic producer.
func prismEventOrigin(event Event) ui.Origin {
 if event.Diagnostic!=nil && event.Diagnostic.Tool!="" && event.Diagnostic.Tool!=Auto && event.Diagnostic.Tool!=Generic {
  return prismOrigin(event.Diagnostic.Tool)
 }
 return prismOrigin(event.Tool)
}

func prismProcessBadge(opts Options,origin ui.Origin,label string,role ui.Role) string {
 terminal := prismTerminal(opts.SemanticColors,opts.Color)
 palette := prismOriginPalette(opts)
 if opts.ViewportWidth > 0 && opts.ViewportWidth <= 32 {
  return terminal.CompactProcessBadge(origin,label,role,palette)
 }
 return terminal.ProcessBadge(origin,label,role,palette)
}

// prismOriginPalette overlays caller settings without mutating shared defaults.
func prismOriginPalette(opts Options) ui.OriginPalette {
 palette:=ui.DefaultOriginPalette()
 for origin,style:=range opts.SemanticColors.OriginColors {if style!="" {palette[ui.Origin(origin)]=style}}
 for origin,style:=range opts.OriginColors {if style!="" {palette[ui.Origin(origin)]=style}}
 return palette
}
