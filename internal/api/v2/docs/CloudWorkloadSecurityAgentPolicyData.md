# CloudWorkloadSecurityAgentPolicyData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**CloudWorkloadSecurityAgentPolicyAttributes**](CloudWorkloadSecurityAgentPolicyAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | The ID of the Agent policy | [optional] 
**Type** | Pointer to [**CloudWorkloadSecurityAgentPolicyType**](CloudWorkloadSecurityAgentPolicyType.md) |  | [optional] [default to POLICY]

## Methods

### NewCloudWorkloadSecurityAgentPolicyData

`func NewCloudWorkloadSecurityAgentPolicyData() *CloudWorkloadSecurityAgentPolicyData`

NewCloudWorkloadSecurityAgentPolicyData instantiates a new CloudWorkloadSecurityAgentPolicyData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCloudWorkloadSecurityAgentPolicyDataWithDefaults

`func NewCloudWorkloadSecurityAgentPolicyDataWithDefaults() *CloudWorkloadSecurityAgentPolicyData`

NewCloudWorkloadSecurityAgentPolicyDataWithDefaults instantiates a new CloudWorkloadSecurityAgentPolicyData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *CloudWorkloadSecurityAgentPolicyData) GetAttributes() CloudWorkloadSecurityAgentPolicyAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *CloudWorkloadSecurityAgentPolicyData) GetAttributesOk() (*CloudWorkloadSecurityAgentPolicyAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *CloudWorkloadSecurityAgentPolicyData) SetAttributes(v CloudWorkloadSecurityAgentPolicyAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *CloudWorkloadSecurityAgentPolicyData) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *CloudWorkloadSecurityAgentPolicyData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *CloudWorkloadSecurityAgentPolicyData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *CloudWorkloadSecurityAgentPolicyData) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *CloudWorkloadSecurityAgentPolicyData) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *CloudWorkloadSecurityAgentPolicyData) GetType() CloudWorkloadSecurityAgentPolicyType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *CloudWorkloadSecurityAgentPolicyData) GetTypeOk() (*CloudWorkloadSecurityAgentPolicyType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *CloudWorkloadSecurityAgentPolicyData) SetType(v CloudWorkloadSecurityAgentPolicyType)`

SetType sets Type field to given value.

### HasType

`func (o *CloudWorkloadSecurityAgentPolicyData) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


