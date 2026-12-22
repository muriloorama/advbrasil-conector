package main

import (
	"encoding/json"
	"strings"
	"testing"
)

// advbrasil: o call-offer-ack e o call-ringing levam só sessão, callID e a contagem;
// nenhum JID, telefone ou LID.
func TestEmitSinaisDaOferta(t *testing.T) {
	b := NewBroker()
	s := b.subscribe("painel", 0)
	defer b.unsubscribe(s)

	b.emitOfferAck("s1", "C1", 3)
	b.emitCallRinging("s1", "C1")

	var ack, toque map[string]any
	if err := json.Unmarshal(<-s.ch, &ack); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(<-s.ch, &toque); err != nil {
		t.Fatal(err)
	}
	if ack["type"] != "call-offer-ack" || ack["sessionId"] != "s1" || ack["id"] != "C1" || ack["participants"] != float64(3) {
		t.Fatalf("call-offer-ack inesperado: %v", ack)
	}
	if toque["type"] != "call-ringing" || toque["sessionId"] != "s1" || toque["id"] != "C1" {
		t.Fatalf("call-ringing inesperado: %v", toque)
	}
	for _, ev := range []map[string]any{ack, toque} {
		for k := range ev {
			if k != "type" && k != "sessionId" && k != "id" && k != "participants" {
				t.Fatalf("campo a mais no evento: %q", k)
			}
		}
		raw, _ := json.Marshal(ev)
		if strings.Contains(string(raw), "@") {
			t.Fatalf("evento com JID: %s", raw)
		}
	}
}
