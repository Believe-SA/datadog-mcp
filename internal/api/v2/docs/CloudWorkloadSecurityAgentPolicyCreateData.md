# CloudWorkloadSecurityAgentPolicyCreateData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**CloudWorkloadSecurityAgentPolicyCreateAttributes**](CloudWorkloadSecurityAgentPolicyCreateAttributes.md) |  | 
**Type** | [**CloudWorkloadSecurityAgentPolicyType**](CloudWorkloadSecurityAgentPolicyType.md) |  | [default to POLICY]

## Methods

### NewCloudWorkloadSecurityAgentPolicyCreateData

`func NewCloudWorkloadSecurityAgentPolicyCreateData(attributes CloudWorkloadSecurityAgentPolicyCreateAttributes, type_ CloudWorkloadSecurityAgentPolicyType, ) *CloudWorkloadSecurityAgentPolicyCreateData`

NewCloudWorkloadSecurityAgentPolicyCreateData instantiates a new CloudWorkloadSecurityAgentPolicyCreateData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCloudWorkloadSecurityAgentPolicyCreateDataWithDefaults

`func NewCloudWorkloadSecurityAgentPolicyCreateDataWithDefaults() *CloudWorkloadSecurityAgentPolicyCreateData`

NewCloudWorkloadSecurityAgentPolicyCreateDataWithDefaults instantiates a new CloudWorkloadSecurityAgentPolicyCreateData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *CloudWorkloadSecurityAgentPolicyCreateData) GetAttributes() CloudWorkloadSecurityAgentPolicyCreateAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *CloudWorkloadSecurityAgentPolicyCreateData) GetAttributesOk() (*CloudWorkloadSecurityAgentPolicyCreateAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *CloudWorkloadSecurityAgentPolicyCreateData) SetAttributes(v CloudWorkloadSecurityAgentPolicyCreateAttributes)`

SetAttributes sets Attributes field to given value.


### GetType

`func (o *CloudWorkloadSecurityAgentPolicyCreateData) GetType() CloudWorkloadSecurityAgentPolicyType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *CloudWorkloadSecurityAgentPolicyCreateData) GetTypeOk() (*CloudWorkloadSecurityAgentPolicyType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *CloudWorkloadSecurityAgentPolicyCreateData) SetType(v CloudWorkloadSecurityAgentPolicyType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


