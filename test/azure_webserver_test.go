package test

import (
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/gruntwork-io/terratest/modules/terraform"
	"github.com/stretchr/testify/assert"
)

var subscriptionID string = "87242c05-ced7-441c-a8a4-7634b66be81e"

func TestAzureLinuxVMCreation(t *testing.T) {
	os.Setenv("PATH", os.Getenv("PATH")+";C:\\Program Files\\Microsoft SDKs\\Azure\\CLI2\\wbin;C:\\Program Files\\Microsoft SDKs\\Azure\\CLI2\\bin")

	terraformOptions := &terraform.Options{
		TerraformDir: "../",
		Vars: map[string]interface{}{
			"label_prefix": "nyab0008",
		},
	}

	defer terraform.Destroy(t, terraformOptions)
	terraform.InitAndApply(t, terraformOptions)

	vmName := terraform.Output(t, terraformOptions, "vm_name")
	resourceGroupName := terraform.Output(t, terraformOptions, "resource_group_name")
	nicName := terraform.Output(t, terraformOptions, "nic_name")

	// Test 1: Confirm VM exists
	t.Run("VMExists", func(t *testing.T) {
		exists := vmExists(t, vmName, resourceGroupName, subscriptionID)
		assert.True(t, exists, "VM %s should exist in resource group %s", vmName, resourceGroupName)
	})

	// Test 2: Confirm NIC exists and is connected to VM
	t.Run("NICConnectedToVM", func(t *testing.T) {
		nicConnected := nicExistsAndConnected(t, vmName, resourceGroupName, subscriptionID, nicName)
		assert.True(t, nicConnected, "VM %s should have NIC %s connected", vmName, nicName)
	})

	// Test 3: Confirm the VM is running the correct Ubuntu version
	t.Run("UbuntuVersion", func(t *testing.T) {
		isCorrectUbuntu := vmRunsUbuntu(t, vmName, resourceGroupName, subscriptionID)
		assert.True(t, isCorrectUbuntu, "VM %s should be running Ubuntu 22.04", vmName)
	})
}

func vmExists(t *testing.T, vmName, resourceGroupName, subscriptionID string) bool {
	cmd := exec.Command("cmd", "/c", "az", "vm", "show",
		"--name", vmName,
		"--resource-group", resourceGroupName,
		"--subscription", subscriptionID,
		"--output", "none")
	return cmd.Run() == nil
}

func nicExistsAndConnected(t *testing.T, vmName, resourceGroupName, subscriptionID, nicName string) bool {
	cmd := exec.Command("cmd", "/c", "az", "vm", "show",
		"--name", vmName,
		"--resource-group", resourceGroupName,
		"--subscription", subscriptionID,
		"--query", "networkProfile.networkInterfaces",
		"--output", "tsv")
	output, err := cmd.Output()
	if err != nil {
		t.Logf("Error getting NIC info: %v", err)
		return false
	}
	result := strings.TrimSpace(string(output))
	t.Logf("NIC info: %s", result)
	return strings.Contains(result, nicName)
}

func vmRunsUbuntu(t *testing.T, vmName, resourceGroupName, subscriptionID string) bool {
	cmd := exec.Command("cmd", "/c", "az", "vm", "show",
		"--name", vmName,
		"--resource-group", resourceGroupName,
		"--subscription", subscriptionID,
		"--query", "storageProfile.imageReference.sku",
		"--output", "tsv")
	output, err := cmd.Output()
	if err != nil {
		t.Logf("Error getting OS info: %v", err)
		return false
	}
	result := strings.TrimSpace(string(output))
	t.Logf("OS SKU: %s", result)
	return result == "22_04-lts-gen2"
}
