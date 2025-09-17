# CsmAgentsAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AgentVersion** | Pointer to **string** | Version of the Datadog Agent. | [optional] 
**AwsFargate** | Pointer to **string** | AWS Fargate details. | [optional] 
**ClusterName** | Pointer to **[]string** | List of cluster names associated with the Agent. | [optional] 
**DatadogAgent** | Pointer to **string** | Unique identifier for the Datadog Agent. | [optional] 
**EcsFargateTaskArn** | Pointer to **string** | ARN of the ECS Fargate task. | [optional] 
**Envs** | Pointer to **[]string** | List of environments associated with the Agent. | [optional] 
**HostId** | Pointer to **int64** | ID of the host. | [optional] 
**Hostname** | Pointer to **string** | Name of the host. | [optional] 
**InstallMethodInstallerVersion** | Pointer to **string** | Version of the installer used for installing the Datadog Agent. | [optional] 
**InstallMethodTool** | Pointer to **string** | Tool used for installing the Datadog Agent. | [optional] 
**IsCsmVmContainersEnabled** | Pointer to **NullableBool** | Indicates if CSM VM Containers is enabled. | [optional] 
**IsCsmVmHostsEnabled** | Pointer to **NullableBool** | Indicates if CSM VM Hosts is enabled. | [optional] 
**IsCspmEnabled** | Pointer to **NullableBool** | Indicates if CSPM is enabled. | [optional] 
**IsCwsEnabled** | Pointer to **NullableBool** | Indicates if CWS is enabled. | [optional] 
**IsCwsRemoteConfigurationEnabled** | Pointer to **NullableBool** | Indicates if CWS Remote Configuration is enabled. | [optional] 
**IsRemoteConfigurationEnabled** | Pointer to **NullableBool** | Indicates if Remote Configuration is enabled. | [optional] 
**Os** | Pointer to **string** | Operating system of the host. | [optional] 

## Methods

### NewCsmAgentsAttributes

`func NewCsmAgentsAttributes() *CsmAgentsAttributes`

NewCsmAgentsAttributes instantiates a new CsmAgentsAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCsmAgentsAttributesWithDefaults

`func NewCsmAgentsAttributesWithDefaults() *CsmAgentsAttributes`

NewCsmAgentsAttributesWithDefaults instantiates a new CsmAgentsAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAgentVersion

`func (o *CsmAgentsAttributes) GetAgentVersion() string`

GetAgentVersion returns the AgentVersion field if non-nil, zero value otherwise.

### GetAgentVersionOk

`func (o *CsmAgentsAttributes) GetAgentVersionOk() (*string, bool)`

GetAgentVersionOk returns a tuple with the AgentVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentVersion

`func (o *CsmAgentsAttributes) SetAgentVersion(v string)`

SetAgentVersion sets AgentVersion field to given value.

### HasAgentVersion

`func (o *CsmAgentsAttributes) HasAgentVersion() bool`

HasAgentVersion returns a boolean if a field has been set.

### GetAwsFargate

`func (o *CsmAgentsAttributes) GetAwsFargate() string`

GetAwsFargate returns the AwsFargate field if non-nil, zero value otherwise.

### GetAwsFargateOk

`func (o *CsmAgentsAttributes) GetAwsFargateOk() (*string, bool)`

GetAwsFargateOk returns a tuple with the AwsFargate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAwsFargate

`func (o *CsmAgentsAttributes) SetAwsFargate(v string)`

SetAwsFargate sets AwsFargate field to given value.

### HasAwsFargate

`func (o *CsmAgentsAttributes) HasAwsFargate() bool`

HasAwsFargate returns a boolean if a field has been set.

### GetClusterName

`func (o *CsmAgentsAttributes) GetClusterName() []string`

GetClusterName returns the ClusterName field if non-nil, zero value otherwise.

### GetClusterNameOk

`func (o *CsmAgentsAttributes) GetClusterNameOk() (*[]string, bool)`

GetClusterNameOk returns a tuple with the ClusterName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClusterName

`func (o *CsmAgentsAttributes) SetClusterName(v []string)`

SetClusterName sets ClusterName field to given value.

### HasClusterName

`func (o *CsmAgentsAttributes) HasClusterName() bool`

HasClusterName returns a boolean if a field has been set.

### GetDatadogAgent

`func (o *CsmAgentsAttributes) GetDatadogAgent() string`

GetDatadogAgent returns the DatadogAgent field if non-nil, zero value otherwise.

### GetDatadogAgentOk

`func (o *CsmAgentsAttributes) GetDatadogAgentOk() (*string, bool)`

GetDatadogAgentOk returns a tuple with the DatadogAgent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDatadogAgent

`func (o *CsmAgentsAttributes) SetDatadogAgent(v string)`

SetDatadogAgent sets DatadogAgent field to given value.

### HasDatadogAgent

`func (o *CsmAgentsAttributes) HasDatadogAgent() bool`

HasDatadogAgent returns a boolean if a field has been set.

### GetEcsFargateTaskArn

`func (o *CsmAgentsAttributes) GetEcsFargateTaskArn() string`

GetEcsFargateTaskArn returns the EcsFargateTaskArn field if non-nil, zero value otherwise.

### GetEcsFargateTaskArnOk

`func (o *CsmAgentsAttributes) GetEcsFargateTaskArnOk() (*string, bool)`

GetEcsFargateTaskArnOk returns a tuple with the EcsFargateTaskArn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEcsFargateTaskArn

`func (o *CsmAgentsAttributes) SetEcsFargateTaskArn(v string)`

SetEcsFargateTaskArn sets EcsFargateTaskArn field to given value.

### HasEcsFargateTaskArn

`func (o *CsmAgentsAttributes) HasEcsFargateTaskArn() bool`

HasEcsFargateTaskArn returns a boolean if a field has been set.

### GetEnvs

`func (o *CsmAgentsAttributes) GetEnvs() []string`

GetEnvs returns the Envs field if non-nil, zero value otherwise.

### GetEnvsOk

`func (o *CsmAgentsAttributes) GetEnvsOk() (*[]string, bool)`

GetEnvsOk returns a tuple with the Envs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnvs

`func (o *CsmAgentsAttributes) SetEnvs(v []string)`

SetEnvs sets Envs field to given value.

### HasEnvs

`func (o *CsmAgentsAttributes) HasEnvs() bool`

HasEnvs returns a boolean if a field has been set.

### SetEnvsNil

`func (o *CsmAgentsAttributes) SetEnvsNil(b bool)`

 SetEnvsNil sets the value for Envs to be an explicit nil

### UnsetEnvs
`func (o *CsmAgentsAttributes) UnsetEnvs()`

UnsetEnvs ensures that no value is present for Envs, not even an explicit nil
### GetHostId

`func (o *CsmAgentsAttributes) GetHostId() int64`

GetHostId returns the HostId field if non-nil, zero value otherwise.

### GetHostIdOk

`func (o *CsmAgentsAttributes) GetHostIdOk() (*int64, bool)`

GetHostIdOk returns a tuple with the HostId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHostId

`func (o *CsmAgentsAttributes) SetHostId(v int64)`

SetHostId sets HostId field to given value.

### HasHostId

`func (o *CsmAgentsAttributes) HasHostId() bool`

HasHostId returns a boolean if a field has been set.

### GetHostname

`func (o *CsmAgentsAttributes) GetHostname() string`

GetHostname returns the Hostname field if non-nil, zero value otherwise.

### GetHostnameOk

`func (o *CsmAgentsAttributes) GetHostnameOk() (*string, bool)`

GetHostnameOk returns a tuple with the Hostname field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHostname

`func (o *CsmAgentsAttributes) SetHostname(v string)`

SetHostname sets Hostname field to given value.

### HasHostname

`func (o *CsmAgentsAttributes) HasHostname() bool`

HasHostname returns a boolean if a field has been set.

### GetInstallMethodInstallerVersion

`func (o *CsmAgentsAttributes) GetInstallMethodInstallerVersion() string`

GetInstallMethodInstallerVersion returns the InstallMethodInstallerVersion field if non-nil, zero value otherwise.

### GetInstallMethodInstallerVersionOk

`func (o *CsmAgentsAttributes) GetInstallMethodInstallerVersionOk() (*string, bool)`

GetInstallMethodInstallerVersionOk returns a tuple with the InstallMethodInstallerVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInstallMethodInstallerVersion

`func (o *CsmAgentsAttributes) SetInstallMethodInstallerVersion(v string)`

SetInstallMethodInstallerVersion sets InstallMethodInstallerVersion field to given value.

### HasInstallMethodInstallerVersion

`func (o *CsmAgentsAttributes) HasInstallMethodInstallerVersion() bool`

HasInstallMethodInstallerVersion returns a boolean if a field has been set.

### GetInstallMethodTool

`func (o *CsmAgentsAttributes) GetInstallMethodTool() string`

GetInstallMethodTool returns the InstallMethodTool field if non-nil, zero value otherwise.

### GetInstallMethodToolOk

`func (o *CsmAgentsAttributes) GetInstallMethodToolOk() (*string, bool)`

GetInstallMethodToolOk returns a tuple with the InstallMethodTool field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInstallMethodTool

`func (o *CsmAgentsAttributes) SetInstallMethodTool(v string)`

SetInstallMethodTool sets InstallMethodTool field to given value.

### HasInstallMethodTool

`func (o *CsmAgentsAttributes) HasInstallMethodTool() bool`

HasInstallMethodTool returns a boolean if a field has been set.

### GetIsCsmVmContainersEnabled

`func (o *CsmAgentsAttributes) GetIsCsmVmContainersEnabled() bool`

GetIsCsmVmContainersEnabled returns the IsCsmVmContainersEnabled field if non-nil, zero value otherwise.

### GetIsCsmVmContainersEnabledOk

`func (o *CsmAgentsAttributes) GetIsCsmVmContainersEnabledOk() (*bool, bool)`

GetIsCsmVmContainersEnabledOk returns a tuple with the IsCsmVmContainersEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsCsmVmContainersEnabled

`func (o *CsmAgentsAttributes) SetIsCsmVmContainersEnabled(v bool)`

SetIsCsmVmContainersEnabled sets IsCsmVmContainersEnabled field to given value.

### HasIsCsmVmContainersEnabled

`func (o *CsmAgentsAttributes) HasIsCsmVmContainersEnabled() bool`

HasIsCsmVmContainersEnabled returns a boolean if a field has been set.

### SetIsCsmVmContainersEnabledNil

`func (o *CsmAgentsAttributes) SetIsCsmVmContainersEnabledNil(b bool)`

 SetIsCsmVmContainersEnabledNil sets the value for IsCsmVmContainersEnabled to be an explicit nil

### UnsetIsCsmVmContainersEnabled
`func (o *CsmAgentsAttributes) UnsetIsCsmVmContainersEnabled()`

UnsetIsCsmVmContainersEnabled ensures that no value is present for IsCsmVmContainersEnabled, not even an explicit nil
### GetIsCsmVmHostsEnabled

`func (o *CsmAgentsAttributes) GetIsCsmVmHostsEnabled() bool`

GetIsCsmVmHostsEnabled returns the IsCsmVmHostsEnabled field if non-nil, zero value otherwise.

### GetIsCsmVmHostsEnabledOk

`func (o *CsmAgentsAttributes) GetIsCsmVmHostsEnabledOk() (*bool, bool)`

GetIsCsmVmHostsEnabledOk returns a tuple with the IsCsmVmHostsEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsCsmVmHostsEnabled

`func (o *CsmAgentsAttributes) SetIsCsmVmHostsEnabled(v bool)`

SetIsCsmVmHostsEnabled sets IsCsmVmHostsEnabled field to given value.

### HasIsCsmVmHostsEnabled

`func (o *CsmAgentsAttributes) HasIsCsmVmHostsEnabled() bool`

HasIsCsmVmHostsEnabled returns a boolean if a field has been set.

### SetIsCsmVmHostsEnabledNil

`func (o *CsmAgentsAttributes) SetIsCsmVmHostsEnabledNil(b bool)`

 SetIsCsmVmHostsEnabledNil sets the value for IsCsmVmHostsEnabled to be an explicit nil

### UnsetIsCsmVmHostsEnabled
`func (o *CsmAgentsAttributes) UnsetIsCsmVmHostsEnabled()`

UnsetIsCsmVmHostsEnabled ensures that no value is present for IsCsmVmHostsEnabled, not even an explicit nil
### GetIsCspmEnabled

`func (o *CsmAgentsAttributes) GetIsCspmEnabled() bool`

GetIsCspmEnabled returns the IsCspmEnabled field if non-nil, zero value otherwise.

### GetIsCspmEnabledOk

`func (o *CsmAgentsAttributes) GetIsCspmEnabledOk() (*bool, bool)`

GetIsCspmEnabledOk returns a tuple with the IsCspmEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsCspmEnabled

`func (o *CsmAgentsAttributes) SetIsCspmEnabled(v bool)`

SetIsCspmEnabled sets IsCspmEnabled field to given value.

### HasIsCspmEnabled

`func (o *CsmAgentsAttributes) HasIsCspmEnabled() bool`

HasIsCspmEnabled returns a boolean if a field has been set.

### SetIsCspmEnabledNil

`func (o *CsmAgentsAttributes) SetIsCspmEnabledNil(b bool)`

 SetIsCspmEnabledNil sets the value for IsCspmEnabled to be an explicit nil

### UnsetIsCspmEnabled
`func (o *CsmAgentsAttributes) UnsetIsCspmEnabled()`

UnsetIsCspmEnabled ensures that no value is present for IsCspmEnabled, not even an explicit nil
### GetIsCwsEnabled

`func (o *CsmAgentsAttributes) GetIsCwsEnabled() bool`

GetIsCwsEnabled returns the IsCwsEnabled field if non-nil, zero value otherwise.

### GetIsCwsEnabledOk

`func (o *CsmAgentsAttributes) GetIsCwsEnabledOk() (*bool, bool)`

GetIsCwsEnabledOk returns a tuple with the IsCwsEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsCwsEnabled

`func (o *CsmAgentsAttributes) SetIsCwsEnabled(v bool)`

SetIsCwsEnabled sets IsCwsEnabled field to given value.

### HasIsCwsEnabled

`func (o *CsmAgentsAttributes) HasIsCwsEnabled() bool`

HasIsCwsEnabled returns a boolean if a field has been set.

### SetIsCwsEnabledNil

`func (o *CsmAgentsAttributes) SetIsCwsEnabledNil(b bool)`

 SetIsCwsEnabledNil sets the value for IsCwsEnabled to be an explicit nil

### UnsetIsCwsEnabled
`func (o *CsmAgentsAttributes) UnsetIsCwsEnabled()`

UnsetIsCwsEnabled ensures that no value is present for IsCwsEnabled, not even an explicit nil
### GetIsCwsRemoteConfigurationEnabled

`func (o *CsmAgentsAttributes) GetIsCwsRemoteConfigurationEnabled() bool`

GetIsCwsRemoteConfigurationEnabled returns the IsCwsRemoteConfigurationEnabled field if non-nil, zero value otherwise.

### GetIsCwsRemoteConfigurationEnabledOk

`func (o *CsmAgentsAttributes) GetIsCwsRemoteConfigurationEnabledOk() (*bool, bool)`

GetIsCwsRemoteConfigurationEnabledOk returns a tuple with the IsCwsRemoteConfigurationEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsCwsRemoteConfigurationEnabled

`func (o *CsmAgentsAttributes) SetIsCwsRemoteConfigurationEnabled(v bool)`

SetIsCwsRemoteConfigurationEnabled sets IsCwsRemoteConfigurationEnabled field to given value.

### HasIsCwsRemoteConfigurationEnabled

`func (o *CsmAgentsAttributes) HasIsCwsRemoteConfigurationEnabled() bool`

HasIsCwsRemoteConfigurationEnabled returns a boolean if a field has been set.

### SetIsCwsRemoteConfigurationEnabledNil

`func (o *CsmAgentsAttributes) SetIsCwsRemoteConfigurationEnabledNil(b bool)`

 SetIsCwsRemoteConfigurationEnabledNil sets the value for IsCwsRemoteConfigurationEnabled to be an explicit nil

### UnsetIsCwsRemoteConfigurationEnabled
`func (o *CsmAgentsAttributes) UnsetIsCwsRemoteConfigurationEnabled()`

UnsetIsCwsRemoteConfigurationEnabled ensures that no value is present for IsCwsRemoteConfigurationEnabled, not even an explicit nil
### GetIsRemoteConfigurationEnabled

`func (o *CsmAgentsAttributes) GetIsRemoteConfigurationEnabled() bool`

GetIsRemoteConfigurationEnabled returns the IsRemoteConfigurationEnabled field if non-nil, zero value otherwise.

### GetIsRemoteConfigurationEnabledOk

`func (o *CsmAgentsAttributes) GetIsRemoteConfigurationEnabledOk() (*bool, bool)`

GetIsRemoteConfigurationEnabledOk returns a tuple with the IsRemoteConfigurationEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsRemoteConfigurationEnabled

`func (o *CsmAgentsAttributes) SetIsRemoteConfigurationEnabled(v bool)`

SetIsRemoteConfigurationEnabled sets IsRemoteConfigurationEnabled field to given value.

### HasIsRemoteConfigurationEnabled

`func (o *CsmAgentsAttributes) HasIsRemoteConfigurationEnabled() bool`

HasIsRemoteConfigurationEnabled returns a boolean if a field has been set.

### SetIsRemoteConfigurationEnabledNil

`func (o *CsmAgentsAttributes) SetIsRemoteConfigurationEnabledNil(b bool)`

 SetIsRemoteConfigurationEnabledNil sets the value for IsRemoteConfigurationEnabled to be an explicit nil

### UnsetIsRemoteConfigurationEnabled
`func (o *CsmAgentsAttributes) UnsetIsRemoteConfigurationEnabled()`

UnsetIsRemoteConfigurationEnabled ensures that no value is present for IsRemoteConfigurationEnabled, not even an explicit nil
### GetOs

`func (o *CsmAgentsAttributes) GetOs() string`

GetOs returns the Os field if non-nil, zero value otherwise.

### GetOsOk

`func (o *CsmAgentsAttributes) GetOsOk() (*string, bool)`

GetOsOk returns a tuple with the Os field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOs

`func (o *CsmAgentsAttributes) SetOs(v string)`

SetOs sets Os field to given value.

### HasOs

`func (o *CsmAgentsAttributes) HasOs() bool`

HasOs returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


