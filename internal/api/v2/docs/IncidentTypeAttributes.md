# IncidentTypeAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CreatedAt** | Pointer to **time.Time** | Timestamp when the incident type was created. | [optional] [readonly] 
**CreatedBy** | Pointer to **string** | A unique identifier that represents the user that created the incident type. | [optional] [readonly] 
**Description** | Pointer to **string** | Text that describes the incident type. | [optional] 
**IsDefault** | Pointer to **bool** | If true, this incident type will be used as the default incident type if a type is not specified during the creation of incident resources. | [optional] [default to false]
**LastModifiedBy** | Pointer to **string** | A unique identifier that represents the user that last modified the incident type. | [optional] [readonly] 
**ModifiedAt** | Pointer to **time.Time** | Timestamp when the incident type was last modified. | [optional] [readonly] 
**Name** | **string** | The name of the incident type. | 
**Prefix** | Pointer to **string** | The string that will be prepended to the incident title across the Datadog app. | [optional] [readonly] 

## Methods

### NewIncidentTypeAttributes

`func NewIncidentTypeAttributes(name string, ) *IncidentTypeAttributes`

NewIncidentTypeAttributes instantiates a new IncidentTypeAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewIncidentTypeAttributesWithDefaults

`func NewIncidentTypeAttributesWithDefaults() *IncidentTypeAttributes`

NewIncidentTypeAttributesWithDefaults instantiates a new IncidentTypeAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCreatedAt

`func (o *IncidentTypeAttributes) GetCreatedAt() time.Time`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *IncidentTypeAttributes) GetCreatedAtOk() (*time.Time, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *IncidentTypeAttributes) SetCreatedAt(v time.Time)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *IncidentTypeAttributes) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### GetCreatedBy

`func (o *IncidentTypeAttributes) GetCreatedBy() string`

GetCreatedBy returns the CreatedBy field if non-nil, zero value otherwise.

### GetCreatedByOk

`func (o *IncidentTypeAttributes) GetCreatedByOk() (*string, bool)`

GetCreatedByOk returns a tuple with the CreatedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedBy

`func (o *IncidentTypeAttributes) SetCreatedBy(v string)`

SetCreatedBy sets CreatedBy field to given value.

### HasCreatedBy

`func (o *IncidentTypeAttributes) HasCreatedBy() bool`

HasCreatedBy returns a boolean if a field has been set.

### GetDescription

`func (o *IncidentTypeAttributes) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *IncidentTypeAttributes) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *IncidentTypeAttributes) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *IncidentTypeAttributes) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetIsDefault

`func (o *IncidentTypeAttributes) GetIsDefault() bool`

GetIsDefault returns the IsDefault field if non-nil, zero value otherwise.

### GetIsDefaultOk

`func (o *IncidentTypeAttributes) GetIsDefaultOk() (*bool, bool)`

GetIsDefaultOk returns a tuple with the IsDefault field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsDefault

`func (o *IncidentTypeAttributes) SetIsDefault(v bool)`

SetIsDefault sets IsDefault field to given value.

### HasIsDefault

`func (o *IncidentTypeAttributes) HasIsDefault() bool`

HasIsDefault returns a boolean if a field has been set.

### GetLastModifiedBy

`func (o *IncidentTypeAttributes) GetLastModifiedBy() string`

GetLastModifiedBy returns the LastModifiedBy field if non-nil, zero value otherwise.

### GetLastModifiedByOk

`func (o *IncidentTypeAttributes) GetLastModifiedByOk() (*string, bool)`

GetLastModifiedByOk returns a tuple with the LastModifiedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastModifiedBy

`func (o *IncidentTypeAttributes) SetLastModifiedBy(v string)`

SetLastModifiedBy sets LastModifiedBy field to given value.

### HasLastModifiedBy

`func (o *IncidentTypeAttributes) HasLastModifiedBy() bool`

HasLastModifiedBy returns a boolean if a field has been set.

### GetModifiedAt

`func (o *IncidentTypeAttributes) GetModifiedAt() time.Time`

GetModifiedAt returns the ModifiedAt field if non-nil, zero value otherwise.

### GetModifiedAtOk

`func (o *IncidentTypeAttributes) GetModifiedAtOk() (*time.Time, bool)`

GetModifiedAtOk returns a tuple with the ModifiedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifiedAt

`func (o *IncidentTypeAttributes) SetModifiedAt(v time.Time)`

SetModifiedAt sets ModifiedAt field to given value.

### HasModifiedAt

`func (o *IncidentTypeAttributes) HasModifiedAt() bool`

HasModifiedAt returns a boolean if a field has been set.

### GetName

`func (o *IncidentTypeAttributes) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *IncidentTypeAttributes) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *IncidentTypeAttributes) SetName(v string)`

SetName sets Name field to given value.


### GetPrefix

`func (o *IncidentTypeAttributes) GetPrefix() string`

GetPrefix returns the Prefix field if non-nil, zero value otherwise.

### GetPrefixOk

`func (o *IncidentTypeAttributes) GetPrefixOk() (*string, bool)`

GetPrefixOk returns a tuple with the Prefix field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrefix

`func (o *IncidentTypeAttributes) SetPrefix(v string)`

SetPrefix sets Prefix field to given value.

### HasPrefix

`func (o *IncidentTypeAttributes) HasPrefix() bool`

HasPrefix returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


