# UpsertCatalogKindRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Description** | Pointer to **string** | Short description of the kind. | [optional] 
**DisplayName** | Pointer to **string** | The display name of the kind. Automatically generated if not provided. | [optional] 
**Kind** | **string** | The name of the kind to create or update. This must be in kebab-case format. | 

## Methods

### NewUpsertCatalogKindRequest

`func NewUpsertCatalogKindRequest(kind string, ) *UpsertCatalogKindRequest`

NewUpsertCatalogKindRequest instantiates a new UpsertCatalogKindRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUpsertCatalogKindRequestWithDefaults

`func NewUpsertCatalogKindRequestWithDefaults() *UpsertCatalogKindRequest`

NewUpsertCatalogKindRequestWithDefaults instantiates a new UpsertCatalogKindRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDescription

`func (o *UpsertCatalogKindRequest) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *UpsertCatalogKindRequest) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *UpsertCatalogKindRequest) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *UpsertCatalogKindRequest) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetDisplayName

`func (o *UpsertCatalogKindRequest) GetDisplayName() string`

GetDisplayName returns the DisplayName field if non-nil, zero value otherwise.

### GetDisplayNameOk

`func (o *UpsertCatalogKindRequest) GetDisplayNameOk() (*string, bool)`

GetDisplayNameOk returns a tuple with the DisplayName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayName

`func (o *UpsertCatalogKindRequest) SetDisplayName(v string)`

SetDisplayName sets DisplayName field to given value.

### HasDisplayName

`func (o *UpsertCatalogKindRequest) HasDisplayName() bool`

HasDisplayName returns a boolean if a field has been set.

### GetKind

`func (o *UpsertCatalogKindRequest) GetKind() string`

GetKind returns the Kind field if non-nil, zero value otherwise.

### GetKindOk

`func (o *UpsertCatalogKindRequest) GetKindOk() (*string, bool)`

GetKindOk returns a tuple with the Kind field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKind

`func (o *UpsertCatalogKindRequest) SetKind(v string)`

SetKind sets Kind field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


