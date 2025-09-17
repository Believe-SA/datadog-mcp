# UpsertCatalogKindResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | Pointer to [**[]KindData**](KindData.md) | List of kind responses. | [optional] 
**Meta** | Pointer to [**KindResponseMeta**](KindResponseMeta.md) |  | [optional] 

## Methods

### NewUpsertCatalogKindResponse

`func NewUpsertCatalogKindResponse() *UpsertCatalogKindResponse`

NewUpsertCatalogKindResponse instantiates a new UpsertCatalogKindResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUpsertCatalogKindResponseWithDefaults

`func NewUpsertCatalogKindResponseWithDefaults() *UpsertCatalogKindResponse`

NewUpsertCatalogKindResponseWithDefaults instantiates a new UpsertCatalogKindResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *UpsertCatalogKindResponse) GetData() []KindData`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *UpsertCatalogKindResponse) GetDataOk() (*[]KindData, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *UpsertCatalogKindResponse) SetData(v []KindData)`

SetData sets Data field to given value.

### HasData

`func (o *UpsertCatalogKindResponse) HasData() bool`

HasData returns a boolean if a field has been set.

### GetMeta

`func (o *UpsertCatalogKindResponse) GetMeta() KindResponseMeta`

GetMeta returns the Meta field if non-nil, zero value otherwise.

### GetMetaOk

`func (o *UpsertCatalogKindResponse) GetMetaOk() (*KindResponseMeta, bool)`

GetMetaOk returns a tuple with the Meta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeta

`func (o *UpsertCatalogKindResponse) SetMeta(v KindResponseMeta)`

SetMeta sets Meta field to given value.

### HasMeta

`func (o *UpsertCatalogKindResponse) HasMeta() bool`

HasMeta returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


