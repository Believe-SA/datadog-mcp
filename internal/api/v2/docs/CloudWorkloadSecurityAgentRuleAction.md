# CloudWorkloadSecurityAgentRuleAction

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Filter** | Pointer to **string** | SECL expression used to target the container to apply the action on | [optional] 
**Hash** | Pointer to **map[string]interface{}** | An empty object indicating the hash action | [optional] 
**Kill** | Pointer to [**CloudWorkloadSecurityAgentRuleKill**](CloudWorkloadSecurityAgentRuleKill.md) |  | [optional] 
**Metadata** | Pointer to [**CloudWorkloadSecurityAgentRuleActionMetadata**](CloudWorkloadSecurityAgentRuleActionMetadata.md) |  | [optional] 
**Set** | Pointer to [**CloudWorkloadSecurityAgentRuleActionSet**](CloudWorkloadSecurityAgentRuleActionSet.md) |  | [optional] 

## Methods

### NewCloudWorkloadSecurityAgentRuleAction

`func NewCloudWorkloadSecurityAgentRuleAction() *CloudWorkloadSecurityAgentRuleAction`

NewCloudWorkloadSecurityAgentRuleAction instantiates a new CloudWorkloadSecurityAgentRuleAction object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCloudWorkloadSecurityAgentRuleActionWithDefaults

`func NewCloudWorkloadSecurityAgentRuleActionWithDefaults() *CloudWorkloadSecurityAgentRuleAction`

NewCloudWorkloadSecurityAgentRuleActionWithDefaults instantiates a new CloudWorkloadSecurityAgentRuleAction object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFilter

`func (o *CloudWorkloadSecurityAgentRuleAction) GetFilter() string`

GetFilter returns the Filter field if non-nil, zero value otherwise.

### GetFilterOk

`func (o *CloudWorkloadSecurityAgentRuleAction) GetFilterOk() (*string, bool)`

GetFilterOk returns a tuple with the Filter field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilter

`func (o *CloudWorkloadSecurityAgentRuleAction) SetFilter(v string)`

SetFilter sets Filter field to given value.

### HasFilter

`func (o *CloudWorkloadSecurityAgentRuleAction) HasFilter() bool`

HasFilter returns a boolean if a field has been set.

### GetHash

`func (o *CloudWorkloadSecurityAgentRuleAction) GetHash() map[string]interface{}`

GetHash returns the Hash field if non-nil, zero value otherwise.

### GetHashOk

`func (o *CloudWorkloadSecurityAgentRuleAction) GetHashOk() (*map[string]interface{}, bool)`

GetHashOk returns a tuple with the Hash field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHash

`func (o *CloudWorkloadSecurityAgentRuleAction) SetHash(v map[string]interface{})`

SetHash sets Hash field to given value.

### HasHash

`func (o *CloudWorkloadSecurityAgentRuleAction) HasHash() bool`

HasHash returns a boolean if a field has been set.

### GetKill

`func (o *CloudWorkloadSecurityAgentRuleAction) GetKill() CloudWorkloadSecurityAgentRuleKill`

GetKill returns the Kill field if non-nil, zero value otherwise.

### GetKillOk

`func (o *CloudWorkloadSecurityAgentRuleAction) GetKillOk() (*CloudWorkloadSecurityAgentRuleKill, bool)`

GetKillOk returns a tuple with the Kill field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKill

`func (o *CloudWorkloadSecurityAgentRuleAction) SetKill(v CloudWorkloadSecurityAgentRuleKill)`

SetKill sets Kill field to given value.

### HasKill

`func (o *CloudWorkloadSecurityAgentRuleAction) HasKill() bool`

HasKill returns a boolean if a field has been set.

### GetMetadata

`func (o *CloudWorkloadSecurityAgentRuleAction) GetMetadata() CloudWorkloadSecurityAgentRuleActionMetadata`

GetMetadata returns the Metadata field if non-nil, zero value otherwise.

### GetMetadataOk

`func (o *CloudWorkloadSecurityAgentRuleAction) GetMetadataOk() (*CloudWorkloadSecurityAgentRuleActionMetadata, bool)`

GetMetadataOk returns a tuple with the Metadata field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetadata

`func (o *CloudWorkloadSecurityAgentRuleAction) SetMetadata(v CloudWorkloadSecurityAgentRuleActionMetadata)`

SetMetadata sets Metadata field to given value.

### HasMetadata

`func (o *CloudWorkloadSecurityAgentRuleAction) HasMetadata() bool`

HasMetadata returns a boolean if a field has been set.

### GetSet

`func (o *CloudWorkloadSecurityAgentRuleAction) GetSet() CloudWorkloadSecurityAgentRuleActionSet`

GetSet returns the Set field if non-nil, zero value otherwise.

### GetSetOk

`func (o *CloudWorkloadSecurityAgentRuleAction) GetSetOk() (*CloudWorkloadSecurityAgentRuleActionSet, bool)`

GetSetOk returns a tuple with the Set field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSet

`func (o *CloudWorkloadSecurityAgentRuleAction) SetSet(v CloudWorkloadSecurityAgentRuleActionSet)`

SetSet sets Set field to given value.

### HasSet

`func (o *CloudWorkloadSecurityAgentRuleAction) HasSet() bool`

HasSet returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


