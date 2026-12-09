package rodlog

import "io"

// emitPrism applies shared viewport and spacing rules to visual collector output.
// Raw and structured streams do not enter this surface.
func (sp *streamProcessor) emitPrism(rendered string) error {
 if rendered == "" { return nil }
 if sp.isDefaultColoredTransform() {
  rendered = string(sp.spacing.apply([]byte(wrapViewport(rendered, sp.opts.ViewportWidth))))
 }
 _, err := io.WriteString(sp.dst, rendered)
 return err
}
