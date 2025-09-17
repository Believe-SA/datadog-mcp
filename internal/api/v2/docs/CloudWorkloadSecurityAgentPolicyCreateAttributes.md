# CloudWorkloadSecurityAgentPolicyCreateAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Description** | Pointer to **string** | The description of the policy | [optional] 
**Enabled** | Pointer to **bool** | Whether the policy is enabled | [optional] 
**HostTags** | Pointer to **[]string** | The host tags defining where this policy is deployed | [optional] 
**HostTagsLists** | Pointer to **[][]string** | The host tags defining where this policy is deployed, the inner values are linked with AND, the outer values are linked with OR | [optional] 
**Name** | **string** | The name of the policy | 

## Methods

### NewCloudWorkloadSecurityAgentPolicyCreateAttributes

`func NewCloudWorkloadSecurityAgentPolicyCreateAttributes(name string, ) *CloudWorkloadSecurityAgentPolicyCreateAttributes`

NewCloudWorkloadSecurityAgentPolicyCreateAttributes instantiates a new CloudWorkloadSecurityAgentPolicyCreateAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCloudWorkloadSecurityAgentPolicyCreateAttributesWithDefaults

`func NewCloudWorkloadSecurityAgentPolicyCreateAttributesWithDefaults() *CloudWorkloadSecurityAgentPolicyCreateAttributes`

NewCloudWorkloadSecurityAgentPolicyCreateAttributesWithDefaults instantiates a new CloudWorkloadSecurityAgentPolicyCreateAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDescription

`func (o *CloudWorkloadSecurityAgentPolicyCreateAttributes) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *CloudWorkloadSecurityAgentPolicyCreateAttributes) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *CloudWorkloadSecurityAgentPolicyCreateAttributes) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *CloudWorkloadSecurityAgentPolicyCreateAttributes) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetEnabled

`func (o *CloudWorkloadSecurityAgentPolicyCreateAttributes) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *CloudWorkloadSecurityAgentPolicyCreateAttributes) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *CloudWorkloadSecurityAgentPolicyCreateAttributes) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.

### HasEnabled

`func (o *CloudWorkloadSecurityAgentPolicyCreateAttributes) HasEnabled() bool`

HasEnabled returns a boolean if a field has been set.

### GetHostTags

`func (o *CloudWorkloadSecurityAgentPolicyCreateAttributes) GetHostTags() []string`

GetHostTags returns the HostTags field if non-nil, zero value otherwise.

### GetHostTagsOk

`func (o *CloudWorkloadSecurityAgentPolicyCreateAttributes) GetHostTagsOk() (*[]string, bool)`

GetHostTagsOk returns a tuple with the HostTags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHostTags

`func (o *CloudWorkloadSecurityAgentPolicyCreateAttributes) SetHostTags(v []string)`

SetHostTags sets HostTags field to given value.

### HasHostTags

`func (o *CloudWorkloadSecurityAgentPolicyCreateAttributes) HasHostTags() bool`

HasHostTags returns a boolean if a field has been set.

### GetHostTagsLists

`func (o *CloudWorkloadSecurityAgentPolicyCreateAttributes) GetHostTagsLists() [][]string`

GetHostTagsLists returns the HostTagsLists field if non-nil, zero value otherwise.

### GetHostTagsListsOk

`func (o *CloudWorkloadSecurityAgentPolicyCreateAttributes) GetHostTagsListsOk() (*[][]string, bool)`

GetHostTagsListsOk returns a tuple with the HostTagsLists field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHostTagsLists

`func (o *CloudWorkloadSecurityAgentPolicyCreateAttributes) SetHostTagsLists(v [][]string)`

SetHostTagsLists sets HostTagsLists field to given value.

### HasHostTagsLists

`func (o *CloudWorkloadSecurityAgentPolicyCreateAttributes) HasHostTagsLists() bool`

HasHostTagsLists returns a boolean if a field has been set.

### GetName

`func (o *CloudWorkloadSecurityAgentPolicyCreateAttributes) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *CloudWorkloadSecurityAgentPolicyCreateAttributes) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *CloudWorkloadSecurityAgentPolicyCreateAttributes) SetName(v string)`

SetName sets Name field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


