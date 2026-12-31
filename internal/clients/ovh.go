/*
Copyright 2021 Upbound Inc.
*/

package clients

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/crossplane/crossplane-runtime/v2/pkg/resource"
	"github.com/crossplane/upjet/v2/pkg/terraform"
	"github.com/ovh/terraform-provider-ovh/v2/ovh"
	"github.com/pkg/errors"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	clusterv1beta1 "github.com/edixos/provider-ovh/apis/cluster/v1beta1"
	namespacedv1beta1 "github.com/edixos/provider-ovh/apis/namespaced/v1beta1"
)

const (
	// error messages
	errNoProviderConfig     = "no providerConfigRef provided"
	errGetProviderConfig    = "cannot get referenced ProviderConfig"
	errTrackUsage           = "cannot track ProviderConfig usage"
	errExtractCredentials   = "cannot extract credentials"
	errUnmarshalCredentials = "cannot unmarshal ovh credentials as JSON"
	errNoValidCredentials   = "cannot find valid credentials"
)

type OVHCredentials struct {
	Endpoint          string `json:"endpoint"`
	ApplicationKey    string `json:"application_key,omitempty"`
	ApplicationSecret string `json:"application_secret,omitempty"`
	ConsumerKey       string `json:"consumer_key,omitempty"`
	ClientID          string `json:"client_id,omitempty"`
	ClientSecret      string `json:"client_secret,omitempty"`
}

// buildCacheKey constructs a cache key from ProviderConfig name and secret reference
func buildCacheKey(providerConfigName string, pcSpec *namespacedv1beta1.ProviderConfigSpec) string {
	var secretNamespace, secretName string
	if pcSpec.Credentials.SecretRef != nil {
		secretNamespace = pcSpec.Credentials.SecretRef.Namespace
		secretName = pcSpec.Credentials.SecretRef.Name
	}
	// Format: providerconfig:namespace/secret
	return fmt.Sprintf("%s:%s/%s", providerConfigName, secretNamespace, secretName)
}

// TerraformSetupBuilder builds Terraform a terraform.SetupFn function which
// returns Terraform provider setup configuration
func TerraformSetupBuilder(version, providerSource, providerVersion string) terraform.SetupFn {
	return func(ctx context.Context, client client.Client, mg resource.Managed) (terraform.Setup, error) {
		ps := terraform.Setup{
			Version: version,
			Requirement: terraform.ProviderRequirement{
				Source:  providerSource,
				Version: providerVersion,
			},
		}

		pcSpec, err := resolveProviderConfig(ctx, client, mg)
		if err != nil {
			return terraform.Setup{}, errors.Wrap(err, "cannot resolve provider config")
		}

		// Build cache key from ProviderConfig reference and secret reference
		var cacheKey string
		switch managed := mg.(type) {
		case resource.LegacyManaged: //nolint:staticcheck // cluster-scoped MRs implement LegacyManaged
			if ref := managed.GetProviderConfigReference(); ref != nil {
				cacheKey = buildCacheKey(ref.Name, pcSpec)
			}
		case resource.ModernManaged:
			if ref := managed.GetProviderConfigReference(); ref != nil {
				cacheKey = buildCacheKey(ref.Name, pcSpec)
			}
		}

		cfg, err := configureClient(ctx, pcSpec, cacheKey, client)
		if err != nil {
			return ps, err
		}

		ps.Configuration = cfg

		// For Framework resources, create and configure a new provider instance
		// The provider will be configured with credentials from cfg
		ps.FrameworkProvider = &ovh.OvhProvider{}

		// For SDKv2 resources, upjet passes ps.Meta straight through as the
		// provider meta to Diff/RefreshWithoutUpgrade/Apply, and never populates
		// it itself. Every OVH SDKv2 resource starts with meta.(*Config), so
		// leaving this nil panics on the first Observe. Cached per effective
		// configuration, since configuring the provider calls the OVH API.
		meta, err := configuredProviderMeta(ctx, cacheKey, cfg)
		if err != nil {
			return ps, err
		}
		ps.Meta = meta

		return ps, nil
	}
}

func configureClient(ctx context.Context, pcSpec *namespacedv1beta1.ProviderConfigSpec, cacheKey string, client client.Client) (map[string]any, error) {
	data, err := resource.CommonCredentialExtractor(ctx, pcSpec.Credentials.Source, client, pcSpec.Credentials.CommonCredentialSelectors)
	if err != nil {
		return nil, errors.Wrap(err, errExtractCredentials)
	}

	var creds OVHCredentials
	if err := json.Unmarshal(data, &creds); err != nil {
		return nil, errors.Wrap(err, errUnmarshalCredentials)
	}

	// Base configuration
	cfg := map[string]any{
		"endpoint":         creds.Endpoint,
		"user_agent_extra": "Crossplane/edixos/provider-ovh",
	}

	// Configure based on credential type
	if creds.ApplicationKey != "" && creds.ApplicationSecret != "" && creds.ConsumerKey != "" {
		// Application key authentication (legacy method)
		cfg["application_key"] = creds.ApplicationKey
		cfg["application_secret"] = creds.ApplicationSecret
		cfg["consumer_key"] = creds.ConsumerKey
		return cfg, nil
	}

	if creds.ClientID != "" && creds.ClientSecret != "" {
		// OAuth/OIDC authentication with token caching
		// Exchange credentials for access token (uses cache to avoid repeated exchanges)
		// cacheKey is based on ProviderConfig name + secret reference, not credential values
		accessToken, err := getOrExchangeToken(ctx, cacheKey, creds.ClientID, creds.ClientSecret, creds.Endpoint)
		if err != nil {
			return nil, errors.Wrap(err, "cannot obtain OAuth access token")
		}

		// Use the access_token parameter instead of client_id/client_secret
		// This way the Terraform provider doesn't perform OAuth exchange itself
		cfg["access_token"] = accessToken

		return cfg, nil
	}

	return cfg, errors.New(errNoValidCredentials)
}

func toSharedPCSpec(pc *clusterv1beta1.ProviderConfig) (*namespacedv1beta1.ProviderConfigSpec, error) {
	if pc == nil {
		return nil, nil
	}
	data, err := json.Marshal(pc.Spec)
	if err != nil {
		return nil, err
	}

	var mSpec namespacedv1beta1.ProviderConfigSpec
	err = json.Unmarshal(data, &mSpec)
	return &mSpec, err
}

func resolveProviderConfig(ctx context.Context, crClient client.Client, mg resource.Managed) (*namespacedv1beta1.ProviderConfigSpec, error) {
	switch managed := mg.(type) {
	case resource.LegacyManaged: //nolint:staticcheck // cluster-scoped MRs implement LegacyManaged
		return resolveLegacy(ctx, crClient, managed)
	case resource.ModernManaged:
		return resolveModern(ctx, crClient, managed)
	default:
		return nil, errors.New("resource is not a managed resource")
	}
}

func resolveLegacy(ctx context.Context, client client.Client, mg resource.LegacyManaged) (*namespacedv1beta1.ProviderConfigSpec, error) { //nolint:staticcheck // cluster-scoped MRs implement LegacyManaged
	configRef := mg.GetProviderConfigReference()
	if configRef == nil {
		return nil, errors.New(errNoProviderConfig)
	}
	pc := &clusterv1beta1.ProviderConfig{}
	if err := client.Get(ctx, types.NamespacedName{Name: configRef.Name}, pc); err != nil {
		return nil, errors.Wrap(err, errGetProviderConfig)
	}

	t := resource.NewLegacyProviderConfigUsageTracker(client, &clusterv1beta1.ProviderConfigUsage{})
	if err := t.Track(ctx, mg); err != nil {
		return nil, errors.Wrap(err, errTrackUsage)
	}

	return toSharedPCSpec(pc)
}

func resolveModern(ctx context.Context, crClient client.Client, mg resource.ModernManaged) (*namespacedv1beta1.ProviderConfigSpec, error) {
	configRef := mg.GetProviderConfigReference()
	if configRef == nil {
		return nil, errors.New(errNoProviderConfig)
	}

	pcRuntimeObj, err := crClient.Scheme().New(namespacedv1beta1.SchemeGroupVersion.WithKind(configRef.Kind))
	if err != nil {
		return nil, errors.Wrap(err, "unknown GVK for ProviderConfig")
	}
	pcObj, ok := pcRuntimeObj.(client.Object)
	if !ok {
		// This indicates a programming error, types are not properly generated
		return nil, errors.New(" is not an Object")
	}

	// Namespace will be ignored if the PC is a cluster-scoped type
	if err := crClient.Get(ctx, types.NamespacedName{Name: configRef.Name, Namespace: mg.GetNamespace()}, pcObj); err != nil {
		return nil, errors.Wrap(err, errGetProviderConfig)
	}

	var pcSpec namespacedv1beta1.ProviderConfigSpec
	pcu := &namespacedv1beta1.ProviderConfigUsage{}
	switch pc := pcObj.(type) {
	case *namespacedv1beta1.ProviderConfig:
		pcSpec = pc.Spec
		if pcSpec.Credentials.SecretRef != nil {
			pcSpec.Credentials.SecretRef.Namespace = mg.GetNamespace()
		}
	case *namespacedv1beta1.ClusterProviderConfig:
		pcSpec = pc.Spec
	default:
		return nil, errors.New("unknown provider config type")
	}
	t := resource.NewProviderConfigUsageTracker(crClient, pcu)
	if err := t.Track(ctx, mg); err != nil {
		return nil, errors.Wrap(err, errTrackUsage)
	}
	return &pcSpec, nil
}
