// SPDX-License-Identifier: BUSL-1.1

package auth_test

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"testing"

	"github.com/go-webauthn/webauthn/protocol/webauthncbor"
	"github.com/go-webauthn/webauthn/protocol/webauthncose"
)

// softAuthenticator is a platform authenticator in software: one P-256
// discoverable credential, user verification always performed, "none"
// attestation. It produces the JSON a browser posts to the finish routes.
type softAuthenticator struct {
	rpID   string
	origin string
	key    *ecdsa.PrivateKey
	id     []byte
	count  uint32
}

func newSoftAuthenticator(t *testing.T, rpID, origin string) *softAuthenticator {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	id := make([]byte, credentialIDBytes)
	_, _ = rand.Read(id)
	return &softAuthenticator{rpID: rpID, origin: origin, key: key, id: id}
}

// credentialIDBytes is the length of the credential ID the authenticator mints.
const credentialIDBytes = 16

const (
	flagUserPresent  = 0x01
	flagUserVerified = 0x04
	flagAttested     = 0x40
)

func (a *softAuthenticator) authenticatorData(t *testing.T, attested bool) []byte {
	t.Helper()
	rpHash := sha256.Sum256([]byte(a.rpID))
	flags := byte(flagUserPresent | flagUserVerified)
	if attested {
		flags |= flagAttested
	}
	data := append(rpHash[:], flags)
	data = binary.BigEndian.AppendUint32(data, a.count)
	if !attested {
		return data
	}
	point, err := a.key.PublicKey.Bytes() // 0x04 || X || Y
	if err != nil {
		t.Fatal(err)
	}
	cose, err := webauthncbor.Marshal(webauthncose.EC2PublicKeyData{
		PublicKeyData: webauthncose.PublicKeyData{
			KeyType: int64(webauthncose.EllipticKey), Algorithm: int64(webauthncose.AlgES256),
		},
		Curve: int64(webauthncose.P256), XCoord: point[1:33], YCoord: point[33:],
	})
	if err != nil {
		t.Fatal(err)
	}
	data = append(data, make([]byte, 16)...) // zero AAGUID
	data = binary.BigEndian.AppendUint16(data, uint16(credentialIDBytes))
	data = append(data, a.id...)
	return append(data, cose...)
}

func (a *softAuthenticator) clientData(t *testing.T, ceremony, challenge string) []byte {
	t.Helper()
	data, err := json.Marshal(map[string]any{
		"type": ceremony, "challenge": challenge, "origin": a.origin, "crossOrigin": false,
	})
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// register answers navigator.credentials.create for a challenge.
func (a *softAuthenticator) register(t *testing.T, challenge string) json.RawMessage {
	t.Helper()
	object, err := webauthncbor.Marshal(map[string]any{
		"fmt": "none", "attStmt": map[string]any{}, "authData": a.authenticatorData(t, true),
	})
	if err != nil {
		t.Fatal(err)
	}
	return a.credentialJSON(t, map[string]any{
		"clientDataJSON":    b64(a.clientData(t, "webauthn.create", challenge)),
		"attestationObject": b64(object),
		"transports":        []string{"internal"},
	})
}

// assert answers navigator.credentials.get, signing under userHandle.
func (a *softAuthenticator) assert(t *testing.T, challenge string, userHandle []byte) json.RawMessage {
	t.Helper()
	a.count++
	authData := a.authenticatorData(t, false)
	clientData := a.clientData(t, "webauthn.get", challenge)
	clientHash := sha256.Sum256(clientData)
	digest := sha256.Sum256(append(authData, clientHash[:]...))
	signature, err := ecdsa.SignASN1(rand.Reader, a.key, digest[:])
	if err != nil {
		t.Fatal(err)
	}
	return a.credentialJSON(t, map[string]any{
		"clientDataJSON":    b64(clientData),
		"authenticatorData": b64(authData),
		"signature":         b64(signature),
		"userHandle":        b64(userHandle),
	})
}

func (a *softAuthenticator) credentialJSON(t *testing.T, response map[string]any) json.RawMessage {
	t.Helper()
	body, err := json.Marshal(map[string]any{
		"id": b64(a.id), "rawId": b64(a.id), "type": "public-key", "response": response,
		"authenticatorAttachment": "platform", "clientExtensionResults": map[string]any{},
	})
	if err != nil {
		t.Fatal(err)
	}
	return body
}

func b64(data []byte) string { return base64.RawURLEncoding.EncodeToString(data) }
