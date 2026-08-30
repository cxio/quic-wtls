package http3

import (
	"crypto/x509"
	"testing"

	tls "github.com/cxio/wtls"
	"github.com/stretchr/testify/require"
)

func TestStdlibConnectionStateCopiesPublicFields(t *testing.T) {
	cert := &x509.Certificate{Raw: []byte("leaf")}
	in := tls.ConnectionState{
		Version:                     tls.VersionTLS13,
		HandshakeComplete:           true,
		DidResume:                   true,
		CipherSuite:                 tls.TLS_AES_128_GCM_SHA256,
		CurveID:                     tls.X25519,
		NegotiatedProtocol:          "h3",
		NegotiatedProtocolIsMutual:  true,
		ServerName:                  "localhost",
		PeerCertificates:            []*x509.Certificate{cert},
		VerifiedChains:              [][]*x509.Certificate{{cert}},
		SignedCertificateTimestamps: [][]byte{{0x01}},
		OCSPResponse:                []byte{0x02},
		TLSUnique:                   []byte{0x03},
		ECHAccepted:                 true,
		HelloRetryRequest:           true,
		LocalCertificate:            [][]byte{{0x04}},
	}

	out := stdlibConnectionState(in)
	require.Equal(t, in.Version, out.Version)
	require.Equal(t, in.HandshakeComplete, out.HandshakeComplete)
	require.Equal(t, in.DidResume, out.DidResume)
	require.Equal(t, in.CipherSuite, out.CipherSuite)
	require.Equal(t, uint16(in.CurveID), uint16(out.CurveID))
	require.Equal(t, in.NegotiatedProtocol, out.NegotiatedProtocol)
	require.Equal(t, in.NegotiatedProtocolIsMutual, out.NegotiatedProtocolIsMutual)
	require.Equal(t, in.ServerName, out.ServerName)
	require.Equal(t, in.PeerCertificates, out.PeerCertificates)
	require.Equal(t, in.VerifiedChains, out.VerifiedChains)
	require.Equal(t, in.SignedCertificateTimestamps, out.SignedCertificateTimestamps)
	require.Equal(t, in.OCSPResponse, out.OCSPResponse)
	require.Equal(t, in.TLSUnique, out.TLSUnique)
	require.Equal(t, in.ECHAccepted, out.ECHAccepted)
	require.Equal(t, in.HelloRetryRequest, out.HelloRetryRequest)
	require.Equal(t, in.LocalCertificate, out.LocalCertificate)
}
