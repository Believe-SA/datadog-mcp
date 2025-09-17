# CloudWorkloadSecurityAgentPolicyUpdateData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**CloudWorkloadSecurityAgentPolicyUpdateAttributes**](CloudWorkloadSecurityAgentPolicyUpdateAttributes.md) |  | 
**Id** | Pointer to **string** | The ID of the Agent policy | [optional] 
**Type** | [**CloudWorkloadSecurityAgentPolicyType**](CloudWorkloadSecurityAgentPolicyType.md) |  | [default to POLICY]

## Methods

### NewCloudWorkloadSecurityAgentPolicyUpdateData

`func NewCloudWorkloadSecurityAgentPolicyUpdateData(attributes CloudWorkloadSecurityAgentPolicyUpdateAttributes, type_ CloudWorkloadSecurityAgentPolicyType, ) *CloudWorkloadSecurityAgentPolicyUpdateData`

NewCloudWorkloadSecurityAgentPolicyUpdateData instantiates a new CloudWorkloadSecurityAgentPolicyUpdateData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCloudWorkloadSecurityAgentPolicyUpdateDataWithDefaults

`func NewCloudWorkloadSecurityAgentPolicyUpdateDataWithDefaults() *CloudWorkloadSecurityAgentPolicyUpdateData`

NewCloudWorkloadSecurityAgentPolicyUpdateDataWithDefaults instantiates a new CloudWorkloadSecurityAgentPolicyUpdateData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *CloudWorkloadSecurityAgentPolicyUpdateData) GetAttributes() CloudWorkloadSecurityAgentPolicyUpdateAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *CloudWorkloadSecurityAgentPolicyUpdateData) GetAttributesOk() (*CloudWorkloadSecurityAgentPolicyUpdateAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *CloudWorkloadSecurityAgentPolicyUpdateData) SetAttributes(v CloudWorkloadSecurityAgentPolicyUpdateAttributes)`

SetAttributes sets Attributes field to given value.


### GetId

`func (o *CloudWorkloadSecurityAgentPolicyUpdateData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *CloudWorkloadSecurityAgentPolicyUpdateData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *CloudWorkloadSecurityAgentPolicyUpdateData) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *CloudWorkloadSecurityAgentPolicyUpdateData) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *CloudWorkloadSecurityAgentPolicyUpdateData) GetType() CloudWorkloadSecurityAgentPolicyType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *CloudWorkloadSecurityAgentPolicyUpdateData) GetTypeOk() (*CloudWorkloadSecurityAgentPolicyType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *CloudWorkloadSecurityAgentPolicyUpdateData) SetType(v CloudWorkloadSecurityAgentPolicyType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


