# UpsertCatalogEntityResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | Pointer to [**[]EntityData**](EntityData.md) | List of entity data. | [optional] 
**Included** | Pointer to [**[]EntityResponseIncludedSchema**](EntityResponseIncludedSchema.md) | Upsert entity response included. | [optional] 
**Meta** | Pointer to [**EntityResponseMeta**](EntityResponseMeta.md) |  | [optional] 

## Methods

### NewUpsertCatalogEntityResponse

`func NewUpsertCatalogEntityResponse() *UpsertCatalogEntityResponse`

NewUpsertCatalogEntityResponse instantiates a new UpsertCatalogEntityResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUpsertCatalogEntityResponseWithDefaults

`func NewUpsertCatalogEntityResponseWithDefaults() *UpsertCatalogEntityResponse`

NewUpsertCatalogEntityResponseWithDefaults instantiates a new UpsertCatalogEntityResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *UpsertCatalogEntityResponse) GetData() []EntityData`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *UpsertCatalogEntityResponse) GetDataOk() (*[]EntityData, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *UpsertCatalogEntityResponse) SetData(v []EntityData)`

SetData sets Data field to given value.

### HasData

`func (o *UpsertCatalogEntityResponse) HasData() bool`

HasData returns a boolean if a field has been set.

### GetIncluded

`func (o *UpsertCatalogEntityResponse) GetIncluded() []EntityResponseIncludedSchema`

GetIncluded returns the Included field if non-nil, zero value otherwise.

### GetIncludedOk

`func (o *UpsertCatalogEntityResponse) GetIncludedOk() (*[]EntityResponseIncludedSchema, bool)`

GetIncludedOk returns a tuple with the Included field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncluded

`func (o *UpsertCatalogEntityResponse) SetIncluded(v []EntityResponseIncludedSchema)`

SetIncluded sets Included field to given value.

### HasIncluded

`func (o *UpsertCatalogEntityResponse) HasIncluded() bool`

HasIncluded returns a boolean if a field has been set.

### GetMeta

`func (o *UpsertCatalogEntityResponse) GetMeta() EntityResponseMeta`

GetMeta returns the Meta field if non-nil, zero value otherwise.

### GetMetaOk

`func (o *UpsertCatalogEntityResponse) GetMetaOk() (*EntityResponseMeta, bool)`

GetMetaOk returns a tuple with the Meta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeta

`func (o *UpsertCatalogEntityResponse) SetMeta(v EntityResponseMeta)`

SetMeta sets Meta field to given value.

### HasMeta

`func (o *UpsertCatalogEntityResponse) HasMeta() bool`

HasMeta returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


