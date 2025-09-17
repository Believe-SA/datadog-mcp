# EscalationPolicy

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | Pointer to [**EscalationPolicyData**](EscalationPolicyData.md) |  | [optional] 
**Included** | Pointer to [**[]EscalationPolicyIncluded**](EscalationPolicyIncluded.md) | Provides any included related resources, such as steps or targets, returned with the policy. | [optional] 

## Methods

### NewEscalationPolicy

`func NewEscalationPolicy() *EscalationPolicy`

NewEscalationPolicy instantiates a new EscalationPolicy object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEscalationPolicyWithDefaults

`func NewEscalationPolicyWithDefaults() *EscalationPolicy`

NewEscalationPolicyWithDefaults instantiates a new EscalationPolicy object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *EscalationPolicy) GetData() EscalationPolicyData`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *EscalationPolicy) GetDataOk() (*EscalationPolicyData, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *EscalationPolicy) SetData(v EscalationPolicyData)`

SetData sets Data field to given value.

### HasData

`func (o *EscalationPolicy) HasData() bool`

HasData returns a boolean if a field has been set.

### GetIncluded

`func (o *EscalationPolicy) GetIncluded() []EscalationPolicyIncluded`

GetIncluded returns the Included field if non-nil, zero value otherwise.

### GetIncludedOk

`func (o *EscalationPolicy) GetIncludedOk() (*[]EscalationPolicyIncluded, bool)`

GetIncludedOk returns a tuple with the Included field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncluded

`func (o *EscalationPolicy) SetIncluded(v []EscalationPolicyIncluded)`

SetIncluded sets Included field to given value.

### HasIncluded

`func (o *EscalationPolicy) HasIncluded() bool`

HasIncluded returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


