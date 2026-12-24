# Rodlog control plane

Status: experimental, disabled by default.

## Wire protocol

Each frame is LF terminated:

    RLC1;<session-marker>;<kind>;<payload>

Supported kinds:

- cwd: standard Base64 encoded absolute directory.
- step: restricted ASCII step identifier.
- result: duration in nanoseconds and exit code,
  separated by a colon.

Limits:

- Session marker: 128 bytes.
- Payload: 2048 bytes.
- Decoder frame buffer: 2304 bytes.
- Exit code: unsigned 8-bit integer.
- Duration: nonnegative signed 64-bit nanoseconds.

Invalid frames are discarded. Oversized frames are
discarded until the next LF. Incomplete EOF frames
are never emitted.

The decoder has a single owner and synchronously
delivers typed events. It retains no event queue.

## Security and ordering

A session marker is a correlation identifier, not
authentication.

The descriptor must be owned and managed by the
future supervisor. The decoder does not establish
trust in the sender.

Control events are not ordered relative to stdout
or stderr by this protocol alone.

Renderer integration requires an explicit ordering
contract, descriptor lifecycle management, bounded
backpressure, and transport failure handling.

The existing OSC transport remains unchanged.
