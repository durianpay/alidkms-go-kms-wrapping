package alidkms

import (
	"context"
	"encoding/base64"
	"fmt"
	"os"
	"sync/atomic"

	"github.com/alibabacloud-go/tea/tea"
	dedicatedkmsopenapi "github.com/aliyun/alibabacloud-dkms-gcs-go-sdk/openapi"
	dedicatedkmssdk "github.com/aliyun/alibabacloud-dkms-gcs-go-sdk/sdk"
	wrapping "github.com/openbao/go-kms-wrapping/v2"
)

const Type wrapping.WrapperType = "alidkms"

// Wrapper is a Wrapper that uses AliCloud's KMS
type Wrapper struct {
	client       kmsClient
	keyId        string
	currentKeyId *atomic.Value
}

// These constants contain the accepted env vars; the Vault one is for backwards compat
const (
	EnvAliDkmsWrapperKeyId   = "ALIDKMS_WRAPPER_KEY_ID"
	EnvVaultAliDkmsSealKeyId = "VAULT_ALIDKMS_SEAL_KEY_ID"
)

const (
	AliDkmsDefaultAlgorithm = "AES_GCM"
	AliDkmsIvLength         = 12
)

// Ensure that we are implementing Wrapper
var _ wrapping.Wrapper = (*Wrapper)(nil)

// NewWrapper creates a new AliCloud Wrapper
func NewWrapper() *Wrapper {
	k := &Wrapper{
		currentKeyId: new(atomic.Value),
	}
	k.currentKeyId.Store("")
	return k
}

func (k *Wrapper) SetConfig(_ context.Context, opt ...wrapping.Option) (*wrapping.WrapperConfig, error) {
	opts, err := getOpts(opt...)
	if err != nil {
		return nil, err
	}

	// Check and set KeyId
	switch {
	case os.Getenv(EnvAliDkmsWrapperKeyId) != "" && !opts.Options.WithDisallowEnvVars:
		k.keyId = os.Getenv(EnvAliDkmsWrapperKeyId)
	case opts.WithKeyId != "":
		k.keyId = opts.WithKeyId
	default:
		return nil, fmt.Errorf("key id not found (env or config) for alidkms wrapper configuration")
	}

	region := ""
	if k.client == nil {
		if !opts.Options.WithDisallowEnvVars {
			region = os.Getenv("ALICLOUD_REGION")
		}

		if region == "" {
			region = opts.withRegion
		}

		credConfig := &dedicatedkmsopenapi.Config{
			Protocol:         tea.String("https"),
			RegionId:         tea.String(region),
			Ca:               tea.String(opts.withCa),
			ClientKeyContent: tea.String(opts.withClientKey),
			Password:         tea.String(opts.withPassword),
			Endpoint:         tea.String(opts.withEndpoint),
		}

		dkmsClient, err := dedicatedkmssdk.NewClient(credConfig)
		if err != nil {
			return nil, err
		}

		k.client = dkmsClient
	}

	// Test by getting random string
	getRandomRequest := &dedicatedkmssdk.GenerateRandomRequest{
		Length: tea.Int32(16),
	}

	response, err := k.client.GenerateRandom(getRandomRequest)
	if err != nil {
		return nil, fmt.Errorf("error fetching alidkms random string: %w", err)
	}

	if response == nil || response.Random == nil || len(response.Random) != 16 {
		return nil, fmt.Errorf("could not get random string")
	}

	// Map that holds non-sensitive configuration info
	wrapConfig := new(wrapping.WrapperConfig)
	wrapConfig.Metadata = make(map[string]string)
	wrapConfig.Metadata["region"] = region
	wrapConfig.Metadata["kms_key_id"] = k.keyId

	return wrapConfig, nil
}

// Type returns the type for this particular wrapper implementation
func (k *Wrapper) Type(_ context.Context) (wrapping.WrapperType, error) {
	return Type, nil
}

// KeyId returns the last known key id
func (k *Wrapper) KeyId(_ context.Context) (string, error) {
	return k.currentKeyId.Load().(string), nil
}

// Encrypt is used to encrypt the master key using the the AliCloud CMK.
// This returns the ciphertext, and/or any errors from this
// call. This should be called after the KMS client has been instantiated.
func (k *Wrapper) Encrypt(_ context.Context, plaintext []byte, opt ...wrapping.Option) (*wrapping.BlobInfo, error) {
	if plaintext == nil {
		return nil, fmt.Errorf("given plaintext for encryption is nil")
	}

	env, err := wrapping.EnvelopeEncrypt(plaintext, opt...)
	if err != nil {
		return nil, fmt.Errorf("error wrapping data: %w", err)
	}

	encryptRequest := &dedicatedkmssdk.EncryptRequest{
		KeyId:     tea.String(k.keyId),
		Algorithm: tea.String(AliDkmsDefaultAlgorithm),
		Plaintext: []byte(base64.StdEncoding.EncodeToString(env.Key)),
	}

	encryptResponse, err := k.client.Encrypt(encryptRequest)
	if err != nil {
		return nil, fmt.Errorf("error encrypting data: %w", err)
	}

	combinedIvAndCipher := append(encryptResponse.Iv, encryptResponse.CiphertextBlob...)

	// Store the current key id
	keyId := tea.StringValue(encryptResponse.KeyId)
	k.currentKeyId.Store(keyId)

	ret := &wrapping.BlobInfo{
		Ciphertext: env.Ciphertext,
		Iv:         env.Iv,
		KeyInfo: &wrapping.KeyInfo{
			KeyId:      keyId,
			WrappedKey: combinedIvAndCipher,
		},
	}

	return ret, nil
}

// Decrypt is used to decrypt the ciphertext. This should be called after Init.
func (k *Wrapper) Decrypt(_ context.Context, in *wrapping.BlobInfo, opt ...wrapping.Option) ([]byte, error) {
	if in == nil {
		return nil, fmt.Errorf("given input for decryption is nil")
	}

	if len(in.KeyInfo.WrappedKey) <= AliDkmsIvLength {
		return nil, fmt.Errorf("invalid ciphertext length")
	}

	decryptRequest := &dedicatedkmssdk.DecryptRequest{
		KeyId:          tea.String(in.KeyInfo.KeyId),
		Algorithm:      tea.String(AliDkmsDefaultAlgorithm),
		Iv:             in.KeyInfo.WrappedKey[0:AliDkmsIvLength],
		CiphertextBlob: in.KeyInfo.WrappedKey[AliDkmsIvLength:],
	}

	decryptResponse, err := k.client.Decrypt(decryptRequest)
	if err != nil {
		return nil, fmt.Errorf("cannot decrypt secret: %w", err)
	}

	keyBytes, err := base64.StdEncoding.DecodeString(string(decryptResponse.Plaintext))
	if err != nil {
		return nil, fmt.Errorf("cannot decode envelope: %w", err)
	}

	envInfo := &wrapping.EnvelopeInfo{
		Key:        keyBytes,
		Iv:         in.Iv,
		Ciphertext: in.Ciphertext,
	}

	plaintext, err := wrapping.EnvelopeDecrypt(envInfo, opt...)
	if err != nil {
		return nil, fmt.Errorf("error decrypting data: %w", err)
	}

	return plaintext, nil
}

type kmsClient interface {
	Decrypt(request *dedicatedkmssdk.DecryptRequest) (response *dedicatedkmssdk.DecryptResponse, err error)
	GenerateRandom(request *dedicatedkmssdk.GenerateRandomRequest) (response *dedicatedkmssdk.GenerateRandomResponse, err error)
	Encrypt(request *dedicatedkmssdk.EncryptRequest) (response *dedicatedkmssdk.EncryptResponse, err error)
}
