package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	_ "github.com/mattn/go-sqlite3"
	"github.com/openclaw/wacli/internal/lock"
	"github.com/openclaw/wacli/internal/sqliteutil"
	"github.com/spf13/cobra"
	"go.mau.fi/whatsmeow/proto/waAdv"
	"go.mau.fi/whatsmeow/store/sqlstore"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/util/keys"
	waLog "go.mau.fi/whatsmeow/util/log"
)

// baileysBuf decodes Baileys' JSON Buffer ({"type":"Buffer","data":"<b64>"}) or a bare base64 string.
type baileysBuf []byte

func (b *baileysBuf) UnmarshalJSON(raw []byte) error {
	var s string
	if err := json.Unmarshal(raw, &s); err == nil {
		d, err := base64.StdEncoding.DecodeString(s)
		if err != nil {
			return err
		}
		*b = d
		return nil
	}
	var o struct {
		Data string `json:"data"`
	}
	if err := json.Unmarshal(raw, &o); err != nil {
		return err
	}
	d, err := base64.StdEncoding.DecodeString(o.Data)
	if err != nil {
		return err
	}
	*b = d
	return nil
}

type baileysKeyPair struct {
	Private baileysBuf `json:"private"`
	Public  baileysBuf `json:"public"`
}

type baileysCreds struct {
	NoiseKey          baileysKeyPair `json:"noiseKey"`
	SignedIdentityKey baileysKeyPair `json:"signedIdentityKey"`
	SignedPreKey      struct {
		KeyPair   baileysKeyPair `json:"keyPair"`
		Signature baileysBuf     `json:"signature"`
		KeyID     uint32         `json:"keyId"`
	} `json:"signedPreKey"`
	RegistrationID uint32     `json:"registrationId"`
	AdvSecretKey   baileysBuf `json:"advSecretKey"`
	Me             struct {
		ID   string `json:"id"`
		LID  string `json:"lid"`
		Name string `json:"name"`
	} `json:"me"`
	Account struct {
		Details             baileysBuf `json:"details"`
		AccountSignatureKey baileysBuf `json:"accountSignatureKey"`
		AccountSignature    baileysBuf `json:"accountSignature"`
		DeviceSignature     baileysBuf `json:"deviceSignature"`
	} `json:"account"`
	Platform   string `json:"platform"`
	Registered bool   `json:"registered"`
}

func to32(b baileysBuf, what string) ([32]byte, error) {
	var out [32]byte
	if len(b) != 32 {
		return out, fmt.Errorf("%s: esperado 32 bytes, veio %d", what, len(b))
	}
	copy(out[:], b)
	return out, nil
}

func newAuthImportBaileysCmd(flags *rootFlags) *cobra.Command {
	var from string
	var force, dryRun bool
	cmd := &cobra.Command{
		Use:   "import-baileys",
		Short: "Import a Baileys session (creds.json) into the wacli store, reusing the paired device",
		Long: "Reads creds.json from a Baileys auth dir and writes the device identity into session.db.\n" +
			"Imports: noise/identity keys, signed prekey, registration id, adv secret, JID/LID, account signature, push name, platform.\n" +
			"NOT imported: Signal sessions and prekeys (whatsmeow regenerates them; old chats re-key on first message).\n" +
			"Stop the Baileys bot before running wacli with the imported device (two clients on one device kick each other).",
		RunE: func(cmd *cobra.Command, args []string) error {
			if from == "" {
				return fmt.Errorf("--from <baileys auth dir> is required")
			}
			storeDir, err := resolveStoreDir(flags)
			if err != nil {
				return err
			}
			raw, err := os.ReadFile(filepath.Join(from, "creds.json"))
			if err != nil {
				return fmt.Errorf("ler creds.json: %w", err)
			}
			var c baileysCreds
			if err := json.Unmarshal(raw, &c); err != nil {
				return fmt.Errorf("parse creds.json: %w", err)
			}
			if !c.Registered || c.Me.ID == "" {
				return fmt.Errorf("creds.json sem sessão registrada (registered=false ou me.id vazio)")
			}
			noisePriv, err := to32(c.NoiseKey.Private, "noiseKey.private")
			if err != nil {
				return err
			}
			idPriv, err := to32(c.SignedIdentityKey.Private, "signedIdentityKey.private")
			if err != nil {
				return err
			}
			spkPriv, err := to32(c.SignedPreKey.KeyPair.Private, "signedPreKey.private")
			if err != nil {
				return err
			}
			if len(c.SignedPreKey.Signature) != 64 {
				return fmt.Errorf("signedPreKey.signature: esperado 64 bytes, veio %d", len(c.SignedPreKey.Signature))
			}
			jid, err := types.ParseJID(c.Me.ID)
			if err != nil {
				return fmt.Errorf("me.id inválido: %w", err)
			}
			var lid types.JID
			if c.Me.LID != "" {
				if lid, err = types.ParseJID(c.Me.LID); err != nil {
					return fmt.Errorf("me.lid inválido: %w", err)
				}
			}
			if len(c.Account.Details) == 0 || len(c.Account.AccountSignatureKey) == 0 || len(c.Account.AccountSignature) == 0 || len(c.Account.DeviceSignature) == 0 {
				return fmt.Errorf("creds.json: bloco account incompleto (sessão não pareada como device)")
			}
			fmt.Fprintf(cmd.OutOrStdout(), "creds OK: jid=%s lid=%s platform=%s regId=%d\n", jid, lid, c.Platform, c.RegistrationID)
			if dryRun {
				fmt.Fprintln(cmd.OutOrStdout(), "dry-run: nada gravado")
				return nil
			}
			if err := os.MkdirAll(storeDir, 0o700); err != nil {
				return err
			}
			lk, err := lock.AcquireWithTimeout(context.Background(), storeDir, flags.lockWait)
			if err != nil {
				return err
			}
			defer func() { _ = lk.Release() }()
			sessionPath := filepath.Join(storeDir, "session.db")
			ctx := context.Background()
			container, err := sqlstore.New(ctx, "sqlite3", sqliteutil.FileURI(sessionPath, "_foreign_keys=on"), waLog.Noop)
			if err != nil {
				return fmt.Errorf("abrir session.db: %w", err)
			}
			defer container.Close()
			if existing, err := container.GetFirstDevice(ctx); err == nil && existing != nil && existing.ID != nil {
				if !force {
					return fmt.Errorf("session.db já tem um device (%s); use --force para sobrescrever", existing.ID)
				}
				if err := existing.Delete(ctx); err != nil {
					return fmt.Errorf("remover device antigo: %w", err)
				}
			}
			dev := container.NewDevice()
			dev.NoiseKey = keys.NewKeyPairFromPrivateKey(noisePriv)
			dev.IdentityKey = keys.NewKeyPairFromPrivateKey(idPriv)
			var sig [64]byte
			copy(sig[:], c.SignedPreKey.Signature)
			dev.SignedPreKey = &keys.PreKey{
				KeyPair:   *keys.NewKeyPairFromPrivateKey(spkPriv),
				KeyID:     c.SignedPreKey.KeyID,
				Signature: &sig,
			}
			dev.RegistrationID = c.RegistrationID
			dev.AdvSecretKey = c.AdvSecretKey
			dev.ID = &jid
			dev.LID = lid
			dev.PushName = c.Me.Name
			dev.Platform = c.Platform
			dev.Account = &waAdv.ADVSignedDeviceIdentity{
				Details:             c.Account.Details,
				AccountSignatureKey: c.Account.AccountSignatureKey,
				AccountSignature:    c.Account.AccountSignature,
				DeviceSignature:     c.Account.DeviceSignature,
			}
			if err := container.PutDevice(ctx, dev); err != nil {
				return fmt.Errorf("gravar device: %w", err)
			}
			_ = sqliteutil.ChmodFiles(sessionPath, 0o600)
			fmt.Fprintf(cmd.OutOrStdout(), "Importado em %s. Pare o bot Baileys e rode: wacli sync --once\n", sessionPath)
			return nil
		},
	}
	cmd.Flags().StringVar(&from, "from", "", "Baileys auth dir containing creds.json (required)")
	cmd.Flags().BoolVar(&force, "force", false, "overwrite an existing device in session.db")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "validate creds.json only, write nothing")
	return cmd
}
