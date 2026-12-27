package rtsp

import (
	"net"
	"testing"

	"github.com/pion/rtp"
)

func TestUDPTracksUseRTSPPeer(t *testing.T) {
	f := NewRTPForwarder()
	peer := &net.TCPAddr{IP: net.ParseIP("127.0.0.2"), Port: 30000}
	if err := f.AddUDPClient("test", peer, 31000, 0); err != nil {
		t.Fatal(err)
	}
	defer f.RemoveClient("test")
	if err := f.AddUDPClient("test", peer, 31000, 31002); err != nil {
		t.Fatal(err)
	}
	c := f.clients["test"]
	for port, conn := range map[int]*net.UDPConn{31000: c.videoConn, 31002: c.audioConn} {
		dst := conn.RemoteAddr().(*net.UDPAddr)
		if !dst.IP.Equal(peer.IP) || dst.Port != port {
			t.Fatalf("unexpected media destination %v", dst)
		}
	}
}

func TestVideoPayloadMatchesSDP(t *testing.T) {
	for _, pt := range []uint8{95, 96} {
		source := &rtp.Packet{Header: rtp.Header{Version: 2, PayloadType: pt, Marker: true, SequenceNumber: 23}, Payload: []byte{1, 2}}
		data, err := marshalVideoRTP(source)
		if err != nil {
			t.Fatal(err)
		}
		var out rtp.Packet
		if err := out.Unmarshal(data); err != nil {
			t.Fatal(err)
		}
		if source.PayloadType != pt || out.PayloadType != 96 || !out.Marker || out.SequenceNumber != 23 || string(out.Payload) != string(source.Payload) {
			t.Fatal("video must use the SDP payload type without mutating the original packet")
		}
	}
}
