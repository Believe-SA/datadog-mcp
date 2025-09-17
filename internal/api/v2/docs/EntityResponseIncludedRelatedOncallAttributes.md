# EntityResponseIncludedRelatedOncallAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Escalations** | Pointer to [**[]EntityResponseIncludedRelatedOncallEscalationItem**](EntityResponseIncludedRelatedOncallEscalationItem.md) | Oncall escalations. | [optional] 
**Provider** | Pointer to **string** | Oncall provider. | [optional] 

## Methods

### NewEntityResponseIncludedRelatedOncallAttributes

`func NewEntityResponseIncludedRelatedOncallAttributes() *EntityResponseIncludedRelatedOncallAttributes`

NewEntityResponseIncludedRelatedOncallAttributes instantiates a new EntityResponseIncludedRelatedOncallAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEntityResponseIncludedRelatedOncallAttributesWithDefaults

`func NewEntityResponseIncludedRelatedOncallAttributesWithDefaults() *EntityResponseIncludedRelatedOncallAttributes`

NewEntityResponseIncludedRelatedOncallAttributesWithDefaults instantiates a new EntityResponseIncludedRelatedOncallAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEscalations

`func (o *EntityResponseIncludedRelatedOncallAttributes) GetEscalations() []EntityResponseIncludedRelatedOncallEscalationItem`

GetEscalations returns the Escalations field if non-nil, zero value otherwise.

### GetEscalationsOk

`func (o *EntityResponseIncludedRelatedOncallAttributes) GetEscalationsOk() (*[]EntityResponseIncludedRelatedOncallEscalationItem, bool)`

GetEscalationsOk returns a tuple with the Escalations field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEscalations

`func (o *EntityResponseIncludedRelatedOncallAttributes) SetEscalations(v []EntityResponseIncludedRelatedOncallEscalationItem)`

SetEscalations sets Escalations field to given value.

### HasEscalations

`func (o *EntityResponseIncludedRelatedOncallAttributes) HasEscalations() bool`

HasEscalations returns a boolean if a field has been set.

### GetProvider

`func (o *EntityResponseIncludedRelatedOncallAttributes) GetProvider() string`

GetProvider returns the Provider field if non-nil, zero value otherwise.

### GetProviderOk

`func (o *EntityResponseIncludedRelatedOncallAttributes) GetProviderOk() (*string, bool)`

GetProviderOk returns a tuple with the Provider field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProvider

`func (o *EntityResponseIncludedRelatedOncallAttributes) SetProvider(v string)`

SetProvider sets Provider field to given value.

### HasProvider

`func (o *EntityResponseIncludedRelatedOncallAttributes) HasProvider() bool`

HasProvider returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


