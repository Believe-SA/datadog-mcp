# IncidentTypeUpdateAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CreatedAt** | Pointer to **time.Time** | Timestamp when the incident type was created. | [optional] [readonly] 
**CreatedBy** | Pointer to **string** | A unique identifier that represents the user that created the incident type. | [optional] [readonly] 
**Description** | Pointer to **string** | Text that describes the incident type. | [optional] 
**IsDefault** | Pointer to **bool** | When true, this incident type will be used as the default type when an incident type is not specified. | [optional] 
**LastModifiedBy** | Pointer to **string** | A unique identifier that represents the user that last modified the incident type. | [optional] [readonly] 
**ModifiedAt** | Pointer to **time.Time** | Timestamp when the incident type was last modified. | [optional] [readonly] 
**Name** | Pointer to **string** | The name of the incident type. | [optional] 
**Prefix** | Pointer to **string** | The string that will be prepended to the incident title across the Datadog app. | [optional] [readonly] 

## Methods

### NewIncidentTypeUpdateAttributes

`func NewIncidentTypeUpdateAttributes() *IncidentTypeUpdateAttributes`

NewIncidentTypeUpdateAttributes instantiates a new IncidentTypeUpdateAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewIncidentTypeUpdateAttributesWithDefaults

`func NewIncidentTypeUpdateAttributesWithDefaults() *IncidentTypeUpdateAttributes`

NewIncidentTypeUpdateAttributesWithDefaults instantiates a new IncidentTypeUpdateAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCreatedAt

`func (o *IncidentTypeUpdateAttributes) GetCreatedAt() time.Time`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *IncidentTypeUpdateAttributes) GetCreatedAtOk() (*time.Time, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *IncidentTypeUpdateAttributes) SetCreatedAt(v time.Time)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *IncidentTypeUpdateAttributes) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### GetCreatedBy

`func (o *IncidentTypeUpdateAttributes) GetCreatedBy() string`

GetCreatedBy returns the CreatedBy field if non-nil, zero value otherwise.

### GetCreatedByOk

`func (o *IncidentTypeUpdateAttributes) GetCreatedByOk() (*string, bool)`

GetCreatedByOk returns a tuple with the CreatedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedBy

`func (o *IncidentTypeUpdateAttributes) SetCreatedBy(v string)`

SetCreatedBy sets CreatedBy field to given value.

### HasCreatedBy

`func (o *IncidentTypeUpdateAttributes) HasCreatedBy() bool`

HasCreatedBy returns a boolean if a field has been set.

### GetDescription

`func (o *IncidentTypeUpdateAttributes) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *IncidentTypeUpdateAttributes) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *IncidentTypeUpdateAttributes) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *IncidentTypeUpdateAttributes) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetIsDefault

`func (o *IncidentTypeUpdateAttributes) GetIsDefault() bool`

GetIsDefault returns the IsDefault field if non-nil, zero value otherwise.

### GetIsDefaultOk

`func (o *IncidentTypeUpdateAttributes) GetIsDefaultOk() (*bool, bool)`

GetIsDefaultOk returns a tuple with the IsDefault field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsDefault

`func (o *IncidentTypeUpdateAttributes) SetIsDefault(v bool)`

SetIsDefault sets IsDefault field to given value.

### HasIsDefault

`func (o *IncidentTypeUpdateAttributes) HasIsDefault() bool`

HasIsDefault returns a boolean if a field has been set.

### GetLastModifiedBy

`func (o *IncidentTypeUpdateAttributes) GetLastModifiedBy() string`

GetLastModifiedBy returns the LastModifiedBy field if non-nil, zero value otherwise.

### GetLastModifiedByOk

`func (o *IncidentTypeUpdateAttributes) GetLastModifiedByOk() (*string, bool)`

GetLastModifiedByOk returns a tuple with the LastModifiedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastModifiedBy

`func (o *IncidentTypeUpdateAttributes) SetLastModifiedBy(v string)`

SetLastModifiedBy sets LastModifiedBy field to given value.

### HasLastModifiedBy

`func (o *IncidentTypeUpdateAttributes) HasLastModifiedBy() bool`

HasLastModifiedBy returns a boolean if a field has been set.

### GetModifiedAt

`func (o *IncidentTypeUpdateAttributes) GetModifiedAt() time.Time`

GetModifiedAt returns the ModifiedAt field if non-nil, zero value otherwise.

### GetModifiedAtOk

`func (o *IncidentTypeUpdateAttributes) GetModifiedAtOk() (*time.Time, bool)`

GetModifiedAtOk returns a tuple with the ModifiedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifiedAt

`func (o *IncidentTypeUpdateAttributes) SetModifiedAt(v time.Time)`

SetModifiedAt sets ModifiedAt field to given value.

### HasModifiedAt

`func (o *IncidentTypeUpdateAttributes) HasModifiedAt() bool`

HasModifiedAt returns a boolean if a field has been set.

### GetName

`func (o *IncidentTypeUpdateAttributes) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *IncidentTypeUpdateAttributes) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *IncidentTypeUpdateAttributes) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *IncidentTypeUpdateAttributes) HasName() bool`

HasName returns a boolean if a field has been set.

### GetPrefix

`func (o *IncidentTypeUpdateAttributes) GetPrefix() string`

GetPrefix returns the Prefix field if non-nil, zero value otherwise.

### GetPrefixOk

`func (o *IncidentTypeUpdateAttributes) GetPrefixOk() (*string, bool)`

GetPrefixOk returns a tuple with the Prefix field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrefix

`func (o *IncidentTypeUpdateAttributes) SetPrefix(v string)`

SetPrefix sets Prefix field to given value.

### HasPrefix

`func (o *IncidentTypeUpdateAttributes) HasPrefix() bool`

HasPrefix returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


