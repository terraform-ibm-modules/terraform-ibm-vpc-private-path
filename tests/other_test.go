// Tests in this file are NOT run in the PR pipeline
package test

import (
	"os"
	"testing"

	"github.com/IBM/go-sdk-core/v5/core"
	"github.com/stretchr/testify/require"
	"github.com/terraform-ibm-modules/ibmcloud-terratest-wrapper/cloudinfo"
	"github.com/terraform-ibm-modules/ibmcloud-terratest-wrapper/testaddons"
	"github.com/terraform-ibm-modules/ibmcloud-terratest-wrapper/testhelper"
)

func TestAddonsDefaultConfiguration(t *testing.T) {
	t.Parallel()

	// Verify ibmcloud_api_key variable is set
	checkVariable := "TF_VAR_ibmcloud_api_key"
	val, present := os.LookupEnv(checkVariable)
	require.True(t, present, checkVariable+" environment variable not set")
	require.NotEqual(t, "", val, checkVariable+" environment variable is empty")

	// Programmatically determine region to use based on availability
	region, _ := testhelper.GetBestVpcRegion(val, "../common-dev-assets/common-go-assets/cloudinfo-region-vpc-gen2-prefs.yaml", "eu-de")

	options := testaddons.TestAddonsOptionsDefault(&testaddons.TestAddonOptions{
		Testing:               t,
		Prefix:                "vpc-pps",
		QuietMode:             false, // Suppress logs except on failure
		OverrideInputMappings: core.BoolPtr(true),
	})

	options.AddonConfig = cloudinfo.NewAddonConfigTerraform(
		options.Prefix,
		"deploy-arch-ibm-is-private-path-service-gateway",
		"fully-configurable",
		map[string]interface{}{
			"region":                         region,
			"private_path_service_endpoints": []string{"vpc-pps.dev.internal"},
		},
	)

	options.AddonConfig.Dependencies = []cloudinfo.AddonConfig{
		// The VPC must be created explicitly because it is disabled by default in the catalog configuration due to this issue(https://github.ibm.com/ibmcloud/content-catalog/issues/6057).
		{
			OfferingName:   "deploy-arch-ibm-slz-vpc",
			OfferingFlavor: "fully-configurable",
			Enabled:        core.BoolPtr(true),
			Inputs: map[string]interface{}{
				"region": region,
			},
			Dependencies: []cloudinfo.AddonConfig{
				// Disable target / route creation to prevent hitting quota in account
				{
					OfferingName:   "deploy-arch-ibm-cloud-monitoring",
					OfferingFlavor: "fully-configurable",
					Inputs: map[string]interface{}{
						"enable_metrics_routing_to_cloud_monitoring": false,
					},
					Enabled: core.BoolPtr(true),
				},
				{
					OfferingName:   "deploy-arch-ibm-activity-tracker",
					OfferingFlavor: "fully-configurable",
					Inputs: map[string]interface{}{
						"enable_activity_tracker_event_routing_to_cloud_logs": false,
					},
					Enabled: core.BoolPtr(true),
				},
			},
		},
	}

	err := options.RunAddonTest()
	require.NoError(t, err)
}
