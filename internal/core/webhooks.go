// Package core provides webhook signature verification.
package core

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
)

// VerifyWebhookSignature checks a Ziviola webhook signature (HMAC-SHA256).
func VerifyWebhookSignature(payload, signature, secret string, toleranceSeconds int) error {
	if toleranceSeconds == 0 {
		toleranceSeconds = 300
	}

	parts := make(map[string]string)
	for _, part := range strings.Split(signature, ",") {
		kv := strings.SplitN(part, "=", 2)
		if len(kv) == 2 {
			parts[kv[0]] = kv[1]
		}
	}

	tsStr, ok := parts["t"]
	if !ok {
		return fmt.Errorf("missing timestamp in signature")
	}
	receivedHex, ok := parts["v1"]
	if !ok {
		return fmt.Errorf("missing v1 in signature")
	}

	timestamp, err := strconv.ParseInt(tsStr, 10, 64)
	if err != nil {
		return fmt.Errorf("invalid timestamp")
	}

	now := time.Now().Unix()
	if math.Abs(float64(now-timestamp)) > float64(toleranceSeconds) {
		return fmt.Errorf("webhook timestamp too old")
	}

	signedPayload := fmt.Sprintf("%d.%s", timestamp, payload)
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(signedPayload))
	expectedHex := hex.EncodeToString(mac.Sum(nil))

	if !hmac.Equal([]byte(expectedHex), []byte(receivedHex)) {
		return fmt.Errorf("webhook signature mismatch")
	}
	return nil
}
