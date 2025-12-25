package signal

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"io"

	"golang.org/x/crypto/hkdf"
)

// Double Ratchet Algorithm
// Reference: https://signal.org/docs/specifications/doubleratchet/

const (
	RootKeySize    = 32
	ChainKeySize   = 32
	MessageKeySize = 32
	NonceSize      = 12
	MaxSkip        = 1000

	ratchetInfo = "MounRatchet"
)

var (
	ErrDecryptFailed  = errors.New("decryption failed")
	ErrTooManySkipped = errors.New("too many skipped messages")
)

// State holds the Double Ratchet state
type State struct {
	DHSend    KeyPair
	DHRecv    [32]byte
	RootKey   [RootKeySize]byte
	CKSend    [ChainKeySize]byte
	CKRecv    [ChainKeySize]byte
	NSend     uint32
	NRecv     uint32
	PNSend    uint32
	Skipped   map[SkipKey][MessageKeySize]byte
}

// SkipKey identifies a skipped message
type SkipKey struct {
	DH [32]byte
	N  uint32
}

// Header is the unencrypted message header
type Header struct {
	DH [32]byte
	PN uint32
	N  uint32
}

// Message is an encrypted Double Ratchet message
type Message struct {
	Header     Header
	Ciphertext []byte
	Nonce      [NonceSize]byte
}

// NewStateInitiator creates state for the initiator after X3DH
func NewStateInitiator(sharedSecret [32]byte, theirDH [32]byte) (*State, error) {
	dh, err := GenerateKeyPair()
	if err != nil {
		return nil, err
	}

	dhOut, err := DH(dh.Private, theirDH)
	if err != nil {
		return nil, err
	}

	rk, ck, err := kdfRK(sharedSecret, dhOut)
	if err != nil {
		return nil, err
	}

	return &State{
		DHSend:  *dh,
		DHRecv:  theirDH,
		RootKey: rk,
		CKSend:  ck,
		Skipped: make(map[SkipKey][MessageKeySize]byte),
	}, nil
}

// NewStateResponder creates state for the responder after X3DH
func NewStateResponder(sharedSecret [32]byte, ourDH *KeyPair) *State {
	return &State{
		DHSend:  *ourDH,
		RootKey: sharedSecret,
		Skipped: make(map[SkipKey][MessageKeySize]byte),
	}
}

// Encrypt encrypts a message
func (s *State) Encrypt(plaintext []byte) (*Message, error) {
	mk, newCK := kdfCK(s.CKSend)
	s.CKSend = newCK

	header := Header{DH: s.DHSend.Public, PN: s.PNSend, N: s.NSend}
	s.NSend++

	ct, nonce, err := aesgcmEncrypt(mk[:], plaintext, encodeHeader(header))
	if err != nil {
		return nil, err
	}

	var nonceArr [NonceSize]byte
	copy(nonceArr[:], nonce)

	return &Message{Header: header, Ciphertext: ct, Nonce: nonceArr}, nil
}

// Decrypt decrypts a message
func (s *State) Decrypt(msg *Message) ([]byte, error) {
	// Try skipped keys
	sk := SkipKey{DH: msg.Header.DH, N: msg.Header.N}
	if mk, ok := s.Skipped[sk]; ok {
		delete(s.Skipped, sk)
		return aesgcmDecrypt(mk[:], msg.Ciphertext, msg.Nonce[:], encodeHeader(msg.Header))
	}

	// DH ratchet step if needed
	if msg.Header.DH != s.DHRecv {
		if err := s.skipKeys(msg.Header.PN); err != nil {
			return nil, err
		}
		if err := s.dhRatchet(msg.Header.DH); err != nil {
			return nil, err
		}
	}

	if err := s.skipKeys(msg.Header.N); err != nil {
		return nil, err
	}

	mk, newCK := kdfCK(s.CKRecv)
	s.CKRecv = newCK
	s.NRecv++

	return aesgcmDecrypt(mk[:], msg.Ciphertext, msg.Nonce[:], encodeHeader(msg.Header))
}

func (s *State) dhRatchet(theirDH [32]byte) error {
	s.PNSend = s.NSend
	s.NSend = 0
	s.NRecv = 0
	s.DHRecv = theirDH

	dhOut, err := DH(s.DHSend.Private, s.DHRecv)
	if err != nil {
		return err
	}
	s.RootKey, s.CKRecv, err = kdfRK(s.RootKey, dhOut)
	if err != nil {
		return err
	}

	newDH, err := GenerateKeyPair()
	if err != nil {
		return err
	}
	s.DHSend = *newDH

	dhOut, err = DH(s.DHSend.Private, s.DHRecv)
	if err != nil {
		return err
	}
	s.RootKey, s.CKSend, err = kdfRK(s.RootKey, dhOut)
	return err
}

func (s *State) skipKeys(until uint32) error {
	if until-s.NRecv > MaxSkip {
		return ErrTooManySkipped
	}
	for s.NRecv < until {
		mk, newCK := kdfCK(s.CKRecv)
		s.CKRecv = newCK
		s.Skipped[SkipKey{DH: s.DHRecv, N: s.NRecv}] = mk
		s.NRecv++
	}
	return nil
}

func kdfRK(rk, dhOut [32]byte) ([32]byte, [32]byte, error) {
	var newRK, ck [32]byte
	input := append(rk[:], dhOut[:]...)
	h := hkdf.New(sha256.New, input, nil, []byte(ratchetInfo))
	if _, err := io.ReadFull(h, newRK[:]); err != nil {
		return newRK, ck, err
	}
	if _, err := io.ReadFull(h, ck[:]); err != nil {
		return newRK, ck, err
	}
	return newRK, ck, nil
}

func kdfCK(ck [32]byte) ([32]byte, [32]byte) {
	var mk, newCK [32]byte
	mac := hmac.New(sha256.New, ck[:])
	mac.Write([]byte{0x01})
	copy(mk[:], mac.Sum(nil))
	mac.Reset()
	mac.Write([]byte{0x02})
	copy(newCK[:], mac.Sum(nil))
	return mk, newCK
}

func encodeHeader(h Header) []byte {
	buf := make([]byte, 40)
	copy(buf[:32], h.DH[:])
	binary.BigEndian.PutUint32(buf[32:36], h.PN)
	binary.BigEndian.PutUint32(buf[36:40], h.N)
	return buf
}

func aesgcmEncrypt(key, plaintext, aad []byte) ([]byte, []byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, nil, err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, nil, err
	}
	return gcm.Seal(nil, nonce, plaintext, aad), nonce, nil
}

func aesgcmDecrypt(key, ciphertext, nonce, aad []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	plaintext, err := gcm.Open(nil, nonce, ciphertext, aad)
	if err != nil {
		return nil, ErrDecryptFailed
	}
	return plaintext, nil
}

