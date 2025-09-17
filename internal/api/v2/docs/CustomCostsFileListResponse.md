# CustomCostsFileListResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | Pointer to [**[]CustomCostsFileMetadataHighLevel**](CustomCostsFileMetadataHighLevel.md) | List of Custom Costs files. | [optional] 
**Meta** | Pointer to [**CustomCostListResponseMeta**](CustomCostListResponseMeta.md) |  | [optional] 

## Methods

### NewCustomCostsFileListResponse

`func NewCustomCostsFileListResponse() *CustomCostsFileListResponse`

NewCustomCostsFileListResponse instantiates a new CustomCostsFileListResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCustomCostsFileListResponseWithDefaults

`func NewCustomCostsFileListResponseWithDefaults() *CustomCostsFileListResponse`

NewCustomCostsFileListResponseWithDefaults instantiates a new CustomCostsFileListResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *CustomCostsFileListResponse) GetData() []CustomCostsFileMetadataHighLevel`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *CustomCostsFileListResponse) GetDataOk() (*[]CustomCostsFileMetadataHighLevel, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *CustomCostsFileListResponse) SetData(v []CustomCostsFileMetadataHighLevel)`

SetData sets Data field to given value.

### HasData

`func (o *CustomCostsFileListResponse) HasData() bool`

HasData returns a boolean if a field has been set.

### GetMeta

`func (o *CustomCostsFileListResponse) GetMeta() CustomCostListResponseMeta`

GetMeta returns the Meta field if non-nil, zero value otherwise.

### GetMetaOk

`func (o *CustomCostsFileListResponse) GetMetaOk() (*CustomCostListResponseMeta, bool)`

GetMetaOk returns a tuple with the Meta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeta

`func (o *CustomCostsFileListResponse) SetMeta(v CustomCostListResponseMeta)`

SetMeta sets Meta field to given value.

### HasMeta

`func (o *CustomCostsFileListResponse) HasMeta() bool`

HasMeta returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


