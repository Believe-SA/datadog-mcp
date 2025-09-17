# CloudWorkloadSecurityAgentPolicyUpdateAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Description** | Pointer to **string** | The description of the policy | [optional] 
**Enabled** | Pointer to **bool** | Whether the policy is enabled | [optional] 
**HostTags** | Pointer to **[]string** | The host tags defining where this policy is deployed | [optional] 
**HostTagsLists** | Pointer to **[][]string** | The host tags defining where this policy is deployed, the inner values are linked with AND, the outer values are linked with OR | [optional] 
**Name** | Pointer to **string** | The name of the policy | [optional] 

## Methods

### NewCloudWorkloadSecurityAgentPolicyUpdateAttributes

`func NewCloudWorkloadSecurityAgentPolicyUpdateAttributes() *CloudWorkloadSecurityAgentPolicyUpdateAttributes`

NewCloudWorkloadSecurityAgentPolicyUpdateAttributes instantiates a new CloudWorkloadSecurityAgentPolicyUpdateAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCloudWorkloadSecurityAgentPolicyUpdateAttributesWithDefaults

`func NewCloudWorkloadSecurityAgentPolicyUpdateAttributesWithDefaults() *CloudWorkloadSecurityAgentPolicyUpdateAttributes`

NewCloudWorkloadSecurityAgentPolicyUpdateAttributesWithDefaults instantiates a new CloudWorkloadSecurityAgentPolicyUpdateAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDescription

`func (o *CloudWorkloadSecurityAgentPolicyUpdateAttributes) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *CloudWorkloadSecurityAgentPolicyUpdateAttributes) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *CloudWorkloadSecurityAgentPolicyUpdateAttributes) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *CloudWorkloadSecurityAgentPolicyUpdateAttributes) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetEnabled

`func (o *CloudWorkloadSecurityAgentPolicyUpdateAttributes) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *CloudWorkloadSecurityAgentPolicyUpdateAttributes) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *CloudWorkloadSecurityAgentPolicyUpdateAttributes) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.

### HasEnabled

`func (o *CloudWorkloadSecurityAgentPolicyUpdateAttributes) HasEnabled() bool`

HasEnabled returns a boolean if a field has been set.

### GetHostTags

`func (o *CloudWorkloadSecurityAgentPolicyUpdateAttributes) GetHostTags() []string`

GetHostTags returns the HostTags field if non-nil, zero value otherwise.

### GetHostTagsOk

`func (o *CloudWorkloadSecurityAgentPolicyUpdateAttributes) GetHostTagsOk() (*[]string, bool)`

GetHostTagsOk returns a tuple with the HostTags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHostTags

`func (o *CloudWorkloadSecurityAgentPolicyUpdateAttributes) SetHostTags(v []string)`

SetHostTags sets HostTags field to given value.

### HasHostTags

`func (o *CloudWorkloadSecurityAgentPolicyUpdateAttributes) HasHostTags() bool`

HasHostTags returns a boolean if a field has been set.

### GetHostTagsLists

`func (o *CloudWorkloadSecurityAgentPolicyUpdateAttributes) GetHostTagsLists() [][]string`

GetHostTagsLists returns the HostTagsLists field if non-nil, zero value otherwise.

### GetHostTagsListsOk

`func (o *CloudWorkloadSecurityAgentPolicyUpdateAttributes) GetHostTagsListsOk() (*[][]string, bool)`

GetHostTagsListsOk returns a tuple with the HostTagsLists field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHostTagsLists

`func (o *CloudWorkloadSecurityAgentPolicyUpdateAttributes) SetHostTagsLists(v [][]string)`

SetHostTagsLists sets HostTagsLists field to given value.

### HasHostTagsLists

`func (o *CloudWorkloadSecurityAgentPolicyUpdateAttributes) HasHostTagsLists() bool`

HasHostTagsLists returns a boolean if a field has been set.

### GetName

`func (o *CloudWorkloadSecurityAgentPolicyUpdateAttributes) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *CloudWorkloadSecurityAgentPolicyUpdateAttributes) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *CloudWorkloadSecurityAgentPolicyUpdateAttributes) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *CloudWorkloadSecurityAgentPolicyUpdateAttributes) HasName() bool`

HasName returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


