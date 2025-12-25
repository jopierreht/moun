package signal

import (
	"crypto/sha256"
	"io"

	"golang.org/x/crypto/hkdf"
)

// X3DH implements Extended Triple Diffie-Hellman key agreement
// Reference: https://signal.org/docs/specifications/x3dh/

const x3dhInfo = "MounX3DH"

// X3DHBundle contains the public keys needed for X3DH
type X3DHBundle struct {
	IdentityKey    [32]byte // Receiver's identity (X25519 form)
	SignedPreKey   [32]byte
	SignedPreKeyID uint32
	Signature      []byte
	OneTimePreKey  *[32]byte // Optional
	OneTimeKeyID   *uint32
}

// X3DHResult contains the output of X3DH
type X3DHResult struct {
	SharedSecret   [32]byte
	EphemeralKey   [32]byte
	UsedOneTimeKey *uint32
}

// X3DHInitiate performs X3DH from the initiator (Alice) side
func X3DHInitiate(
	senderIdentity *IdentityKeyPair,
	senderEphemeral *KeyPair,
	receiverBundle *X3DHBundle,
) (*X3DHResult, error) {
	// Convert Ed25519 identity to X25519 for DH
	senderX25519 := ed25519PrivateToX25519(senderIdentity.Private)

	// DH1 = DH(IKa, SPKb)
	dh1, err := DH(senderX25519, receiverBundle.SignedPreKey)
	if err != nil {
		return nil, err
	}

	// DH2 = DH(EKa, IKb)
	dh2, err := DH(senderEphemeral.Private, receiverBundle.IdentityKey)
	if err != nil {
		return nil, err
	}

	// DH3 = DH(EKa, SPKb)
	dh3, err := DH(senderEphemeral.Private, receiverBundle.SignedPreKey)
	if err != nil {
		return nil, err
	}

	// Concatenate DH outputs
	dhConcat := make([]byte, 0, 128)
	dhConcat = append(dhConcat, dh1[:]...)
	dhConcat = append(dhConcat, dh2[:]...)
	dhConcat = append(dhConcat, dh3[:]...)

	var usedOTK *uint32

	// DH4 = DH(EKa, OPKb) if one-time key available
	if receiverBundle.OneTimePreKey != nil {
		dh4, err := DH(senderEphemeral.Private, *receiverBundle.OneTimePreKey)
		if err != nil {
			return nil, err
		}
		dhConcat = append(dhConcat, dh4[:]...)
		usedOTK = receiverBundle.OneTimeKeyID
	}

	// Derive shared secret
	secret, err := kdfX3DH(dhConcat)
	if err != nil {
		return nil, err
	}

	return &X3DHResult{
		SharedSecret:   secret,
		EphemeralKey:   senderEphemeral.Public,
		UsedOneTimeKey: usedOTK,
	}, nil
}

// X3DHRespond performs X3DH from the responder (Bob) side
func X3DHRespond(
	receiverIdentity *IdentityKeyPair,
	receiverSignedPreKey *KeyPair,
	receiverOneTimeKey *KeyPair, // May be nil
	senderIdentityKey [32]byte,
	senderEphemeralKey [32]byte,
) ([32]byte, error) {
	var secret [32]byte

	receiverX25519 := ed25519PrivateToX25519(receiverIdentity.Private)

	// DH1 = DH(SPKb, IKa)
	dh1, err := DH(receiverSignedPreKey.Private, senderIdentityKey)
	if err != nil {
		return secret, err
	}

	// DH2 = DH(IKb, EKa)
	dh2, err := DH(receiverX25519, senderEphemeralKey)
	if err != nil {
		return secret, err
	}

	// DH3 = DH(SPKb, EKa)
	dh3, err := DH(receiverSignedPreKey.Private, senderEphemeralKey)
	if err != nil {
		return secret, err
	}

	dhConcat := make([]byte, 0, 128)
	dhConcat = append(dhConcat, dh1[:]...)
	dhConcat = append(dhConcat, dh2[:]...)
	dhConcat = append(dhConcat, dh3[:]...)

	if receiverOneTimeKey != nil {
		dh4, err := DH(receiverOneTimeKey.Private, senderEphemeralKey)
		if err != nil {
			return secret, err
		}
		dhConcat = append(dhConcat, dh4[:]...)
	}

	return kdfX3DH(dhConcat)
}

func kdfX3DH(input []byte) ([32]byte, error) {
	var secret [32]byte
	h := hkdf.New(sha256.New, input, nil, []byte(x3dhInfo))
	if _, err := io.ReadFull(h, secret[:]); err != nil {
		return secret, err
	}
	return secret, nil
}

// ed25519PrivateToX25519 converts Ed25519 private key to X25519
func ed25519PrivateToX25519(ed []byte) [32]byte {
	var x [32]byte
	h := sha256.Sum256(ed[:32])
	h[0] &= 248
	h[31] &= 127
	h[31] |= 64
	copy(x[:], h[:])
	return x
}

