# Signal Protocol Implementation

End-to-end encryption using the Signal Protocol specification with **standard Go crypto primitives**.

## Why Not Use Existing Libraries?

Existing Go Signal Protocol libraries (`RadicalApp/libsignal-protocol-go`, `dosco/libsignal-protocol-go`) are:
- **Unmaintained** (6+ years old)
- **Broken dependencies** (`github.com/agl/ed25519` no longer exists)
- **Not production-ready**

The official Signal library (`libsignal`) is Rust-only with bindings for Java/Swift/TypeScript.

## Our Approach

We implement the Signal Protocol using **standard, well-audited Go crypto libraries**:

| Primitive | Library | Purpose |
|-----------|---------|---------|
| X25519 | `golang.org/x/crypto/curve25519` | Diffie-Hellman key exchange |
| Ed25519 | `crypto/ed25519` (stdlib) | Digital signatures |
| AES-256-GCM | `crypto/aes` (stdlib) | Authenticated encryption |
| HKDF-SHA256 | `golang.org/x/crypto/hkdf` | Key derivation |
| HMAC-SHA256 | `crypto/hmac` (stdlib) | Message authentication |

These are the **same primitives** used by Signal and maintained by the Go team.

## Protocol Components

### 1. X3DH Key Exchange (`x3dh.go`)
Extended Triple Diffie-Hellman for initial session establishment.

```
Alice (initiator)           Bob (responder)
─────────────────           ────────────────
IKa (identity)              IKb (identity)
EKa (ephemeral)  ────────►  SPKb (signed prekey)
                            OPKb (one-time prekey)

DH1 = X25519(IKa, SPKb)
DH2 = X25519(EKa, IKb)
DH3 = X25519(EKa, SPKb)
DH4 = X25519(EKa, OPKb)  [optional]

SharedSecret = HKDF(DH1 || DH2 || DH3 || DH4)
```

### 2. Double Ratchet (`ratchet.go`)
Continuous key rotation for forward secrecy.

```
Root Key ──► Chain Key ──► Message Key ──► AES-GCM
    │            │
  (DH)        (HMAC)
    ▼            ▼
New Root    New Chain
```

### 3. Key Types (`keys.go`)
- **Identity Key**: Long-term Ed25519 key pair
- **Signed Pre-Key**: Semi-static X25519 with signature
- **One-Time Pre-Key**: Ephemeral X25519 keys (consumed on use)

## Security Properties

✅ **Forward Secrecy** - Past messages safe if keys compromised  
✅ **Break-in Recovery** - Future messages safe after compromise  
✅ **Asynchronous** - Works when recipient offline  
✅ **Deniability** - Messages can't be attributed

## Client vs Server

**⚠️ Private keys stay on CLIENT devices. Server only stores PUBLIC keys.**

```
┌─────────────┐                    ┌─────────────┐
│   Client    │   Encrypted        │   Client    │
│  (Private   │─────Payload───────►│  (Private   │
│   Keys)     │                    │   Keys)     │
└──────┬──────┘                    └──────┬──────┘
       │                                  │
       │      ┌──────────────┐            │
       └─────►│    Server    │◄───────────┘
              │ (Public Keys │
              │    Only)     │
              └──────────────┘
```

## References

- [X3DH Specification](https://signal.org/docs/specifications/x3dh/)
- [Double Ratchet Specification](https://signal.org/docs/specifications/doubleratchet/)
- [Signal Protocol Overview](https://signal.org/docs/)
