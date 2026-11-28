# Recorded Frames

Frames written by the protocol's Rust reference SDK (`write_frame`) for the requests and
responses in `protocol_test.go`. The tests check that `sdk/protocol` encodes the same
values to the same bytes and decodes these bytes back. To record them again, build a
program against that SDK that writes each value with `write_frame` to `<name>.bin`.
