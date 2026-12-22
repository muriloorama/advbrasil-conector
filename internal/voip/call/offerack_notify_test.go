package call

import (
	"log/slog"
	"testing"

	"wacalls/internal/voip/core"

	waBinary "go.mau.fi/whatsmeow/binary"
)

// ackComDevices monta o ack da oferta com n aparelhos do destino e sem relay (o
// HandleCallAck sai cedo depois de avisar, sem abrir conexão).
func ackComDevices(n int) *waBinary.Node {
	devs := make([]waBinary.Node, 0, n)
	for i := 0; i < n; i++ {
		devs = append(devs, waBinary.Node{Tag: "device", Attrs: waBinary.Attrs{"jid": string(rune('a'+i)) + ":1@lid"}})
	}
	return &waBinary.Node{
		Tag:     "ack",
		Attrs:   waBinary.Attrs{"type": "offer"},
		Content: []waBinary.Node{{Tag: "user", Content: devs}},
	}
}

func TestOfferAckAvisaContagemNaSaida(t *testing.T) {
	for _, n := range []int{1, 3} {
		m := NewCallManager(&fakeSock{}, slog.Default())
		m.relay = fakeRelay{}
		m.currentCall = NewOutgoingCall("CALL1", "peer@lid", "caller@lid", core.CallMediaTypeAudio)
		var gotID string
		got := -1
		m.OnOfferAck = func(id string, p int) { gotID, got = id, p }
		m.HandleCallAck(t.Context(), ackComDevices(n))
		if gotID != "CALL1" || got != n {
			t.Fatalf("n=%d: esperava (CALL1, %d), veio (%q, %d)", n, n, gotID, got)
		}
	}
}

func TestOfferAckNaoAvisaSemSaida(t *testing.T) {
	m := NewCallManager(&fakeSock{}, slog.Default())
	m.relay = fakeRelay{}
	chamou := false
	m.OnOfferAck = func(string, int) { chamou = true }
	// sem chamada
	m.HandleCallAck(t.Context(), ackComDevices(2))
	// chamada de entrada
	m.currentCall = NewIncomingCall("IN1", "peer@lid", "peer@lid", "", core.CallMediaTypeAudio)
	m.HandleCallAck(t.Context(), ackComDevices(2))
	// ack com erro ou de outro tipo
	m.currentCall = NewOutgoingCall("CALL2", "peer@lid", "caller@lid", core.CallMediaTypeAudio)
	m.HandleCallAck(t.Context(), &waBinary.Node{Tag: "ack", Attrs: waBinary.Attrs{"type": "offer", "error": "404"}})
	m.HandleCallAck(t.Context(), &waBinary.Node{Tag: "ack", Attrs: waBinary.Attrs{"type": "accept"}})
	if chamou {
		t.Fatal("OnOfferAck não deveria ser chamado sem chamada de saída ou com ack de erro/outro tipo")
	}
}
