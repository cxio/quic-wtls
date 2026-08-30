package http3

import (
	cryptotls "crypto/tls"

	tls "github.com/cxio/wtls"
)

// stdlibConnectionState copies the standard TLS fields from a wTLS connection
// state into a crypto/tls.ConnectionState so it can be passed to net/http APIs
// (Request.TLS, Response.TLS, httptrace.TLSHandshakeDone).
func stdlibConnectionState(state tls.ConnectionState) cryptotls.ConnectionState {
	return cryptotls.ConnectionState{
		Version:                     state.Version,
		HandshakeComplete:           state.HandshakeComplete,
		DidResume:                   state.DidResume,
		CipherSuite:                 state.CipherSuite,
		CurveID:                     cryptotls.CurveID(state.CurveID),
		NegotiatedProtocol:          state.NegotiatedProtocol,
		NegotiatedProtocolIsMutual:  state.NegotiatedProtocolIsMutual,
		ServerName:                  state.ServerName,
		PeerCertificates:            state.PeerCertificates,
		VerifiedChains:              state.VerifiedChains,
		SignedCertificateTimestamps: state.SignedCertificateTimestamps,
		OCSPResponse:                state.OCSPResponse,
		TLSUnique:                   state.TLSUnique,
		ECHAccepted:                 state.ECHAccepted,
		HelloRetryRequest:           state.HelloRetryRequest,
		LocalCertificate:            state.LocalCertificate,
	}
}
