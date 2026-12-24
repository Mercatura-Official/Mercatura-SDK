// SPDX-License-Identifier: MIT
package rpc

import (
	"encoding/json"
	"strings"
	"testing"

	sdk "git.mercaturacore.com/Mercatura-Core/Mercatura-SDK/sdk/go/errors"
)

func TestPrivateBroadcastPageCompatibility(t *testing.T) {
	row := map[string]any{
		"txid": strings.Repeat("1", 64), "wtxid": strings.Repeat("2", 64), "hex": "ab",
		"peers": []any{map[string]any{"address": "peer", "sent": json.Number("10"), "received": json.Number("11")}},
	}
	payload := map[string]any{"transactions": []any{row}}
	legacy, err := ParsePrivateBroadcastPage(payload)
	if err != nil || len(legacy.Transactions) != 1 || legacy.NextCursor != "" ||
		legacy.Transactions[0].Status != "" || legacy.Transactions[0].AttemptsRemaining != nil {
		t.Fatalf("unexpected legacy response: %+v, %v", legacy, err)
	}

	cursor := "2:" + strings.Repeat("2", 64)
	payload["next_cursor"] = cursor
	row["time_added"], row["status"], row["attempts_remaining"] = json.Number("7"), "exhausted", json.Number("0")
	page, err := ParsePrivateBroadcastPage(payload)
	if err != nil || page.NextCursor != cursor || len(page.Transactions) != 1 {
		t.Fatalf("unexpected page: %+v, %v", page, err)
	}
	entry := page.Transactions[0]
	if entry.Status != "exhausted" || entry.AttemptsRemaining == nil || *entry.AttemptsRemaining != 0 {
		t.Fatalf("unexpected entry: %+v", entry)
	}
	row["attempts_remaining"] = json.Number("-1")
	if _, err = ParsePrivateBroadcastPage(payload); err == nil {
		t.Fatal("negative attempts accepted")
	}
}

func TestPrivateBroadcastQueueFullClassification(t *testing.T) {
	queueFull, _ := sdk.NewCore(-37, true)
	inspectionLimit, _ := sdk.NewCore(-38, false)
	if !IsPrivateBroadcastQueueFull(queueFull) || IsPrivateBroadcastQueueFull(inspectionLimit) {
		t.Fatal("incorrect queue-full classification")
	}
}

func TestPrivateBroadcastContinuationRequiresProgress(t *testing.T) {
	for _, payload := range []map[string]any{
		{"transactions": []any{}, "next_cursor": ""},
		{"transactions": []any{}, "next_cursor": "1:" + strings.Repeat("1", 64)},
		{"transactions": []any{}, "next_cursor": strings.Repeat("x", 86)},
		{"next_cursor": "1:" + strings.Repeat("1", 64)},
	} {
		if _, err := ParsePrivateBroadcastPage(payload); err == nil {
			t.Fatal("incomplete continuation accepted")
		}
	}
	if page, err := ParsePrivateBroadcastPage(map[string]any{"transactions": []any{}}); err != nil || page.NextCursor != "" {
		t.Fatal("terminal empty queue rejected", err)
	}
}
