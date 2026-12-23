# QUIC inbound authentication

These server files come from SagerNet/sing-quic at a512d1004402, the version
used by sing-box v1.14.10. See LICENSE. They include the server packet paths
and the internal Hysteria 2 protocol helpers that cannot be imported outside
their Go module. Clients, obfuscation, congestion algorithms, realm support,
TLS, and the QUIC stack continue to use the dependency in go.mod.

At this revision both server implementations read mutable user maps from
their own session goroutines. Locking an inbound's UpdateUsers alone cannot
protect those readers. The local changes synchronize publication and lookup
of each credential pair. Existing streams keep the identity authenticated when
the stream was accepted.

When updating sing-quic, compare both upstream server implementations and
their private packet helpers. Remove this directory and restore the imports
in both inbounds once upstream supports concurrent credential replacement.
