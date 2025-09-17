# OutcomesBatchResponseAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CreatedAt** | Pointer to **time.Time** | Creation time of the rule outcome. | [optional] 
**ModifiedAt** | Pointer to **time.Time** | Time of last rule outcome modification. | [optional] 
**Remarks** | Pointer to **string** | Any remarks regarding the scorecard rule&#39;s evaluation, and supports HTML hyperlinks. | [optional] 
**ServiceName** | Pointer to **string** | The unique name for a service in the catalog. | [optional] 
**State** | Pointer to [**State**](State.md) |  | [optional] 

## Methods

### NewOutcomesBatchResponseAttributes

`func NewOutcomesBatchResponseAttributes() *OutcomesBatchResponseAttributes`

NewOutcomesBatchResponseAttributes instantiates a new OutcomesBatchResponseAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOutcomesBatchResponseAttributesWithDefaults

`func NewOutcomesBatchResponseAttributesWithDefaults() *OutcomesBatchResponseAttributes`

NewOutcomesBatchResponseAttributesWithDefaults instantiates a new OutcomesBatchResponseAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCreatedAt

`func (o *OutcomesBatchResponseAttributes) GetCreatedAt() time.Time`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *OutcomesBatchResponseAttributes) GetCreatedAtOk() (*time.Time, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *OutcomesBatchResponseAttributes) SetCreatedAt(v time.Time)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *OutcomesBatchResponseAttributes) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### GetModifiedAt

`func (o *OutcomesBatchResponseAttributes) GetModifiedAt() time.Time`

GetModifiedAt returns the ModifiedAt field if non-nil, zero value otherwise.

### GetModifiedAtOk

`func (o *OutcomesBatchResponseAttributes) GetModifiedAtOk() (*time.Time, bool)`

GetModifiedAtOk returns a tuple with the ModifiedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifiedAt

`func (o *OutcomesBatchResponseAttributes) SetModifiedAt(v time.Time)`

SetModifiedAt sets ModifiedAt field to given value.

### HasModifiedAt

`func (o *OutcomesBatchResponseAttributes) HasModifiedAt() bool`

HasModifiedAt returns a boolean if a field has been set.

### GetRemarks

`func (o *OutcomesBatchResponseAttributes) GetRemarks() string`

GetRemarks returns the Remarks field if non-nil, zero value otherwise.

### GetRemarksOk

`func (o *OutcomesBatchResponseAttributes) GetRemarksOk() (*string, bool)`

GetRemarksOk returns a tuple with the Remarks field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRemarks

`func (o *OutcomesBatchResponseAttributes) SetRemarks(v string)`

SetRemarks sets Remarks field to given value.

### HasRemarks

`func (o *OutcomesBatchResponseAttributes) HasRemarks() bool`

HasRemarks returns a boolean if a field has been set.

### GetServiceName

`func (o *OutcomesBatchResponseAttributes) GetServiceName() string`

GetServiceName returns the ServiceName field if non-nil, zero value otherwise.

### GetServiceNameOk

`func (o *OutcomesBatchResponseAttributes) GetServiceNameOk() (*string, bool)`

GetServiceNameOk returns a tuple with the ServiceName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServiceName

`func (o *OutcomesBatchResponseAttributes) SetServiceName(v string)`

SetServiceName sets ServiceName field to given value.

### HasServiceName

`func (o *OutcomesBatchResponseAttributes) HasServiceName() bool`

HasServiceName returns a boolean if a field has been set.

### GetState

`func (o *OutcomesBatchResponseAttributes) GetState() State`

GetState returns the State field if non-nil, zero value otherwise.

### GetStateOk

`func (o *OutcomesBatchResponseAttributes) GetStateOk() (*State, bool)`

GetStateOk returns a tuple with the State field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetState

`func (o *OutcomesBatchResponseAttributes) SetState(v State)`

SetState sets State field to given value.

### HasState

`func (o *OutcomesBatchResponseAttributes) HasState() bool`

HasState returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


