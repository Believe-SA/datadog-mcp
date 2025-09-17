# CustomCostsFileUploadResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | Pointer to [**CustomCostsFileMetadataHighLevel**](CustomCostsFileMetadataHighLevel.md) |  | [optional] 
**Meta** | Pointer to [**CustomCostUploadResponseMeta**](CustomCostUploadResponseMeta.md) |  | [optional] 

## Methods

### NewCustomCostsFileUploadResponse

`func NewCustomCostsFileUploadResponse() *CustomCostsFileUploadResponse`

NewCustomCostsFileUploadResponse instantiates a new CustomCostsFileUploadResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCustomCostsFileUploadResponseWithDefaults

`func NewCustomCostsFileUploadResponseWithDefaults() *CustomCostsFileUploadResponse`

NewCustomCostsFileUploadResponseWithDefaults instantiates a new CustomCostsFileUploadResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *CustomCostsFileUploadResponse) GetData() CustomCostsFileMetadataHighLevel`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *CustomCostsFileUploadResponse) GetDataOk() (*CustomCostsFileMetadataHighLevel, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *CustomCostsFileUploadResponse) SetData(v CustomCostsFileMetadataHighLevel)`

SetData sets Data field to given value.

### HasData

`func (o *CustomCostsFileUploadResponse) HasData() bool`

HasData returns a boolean if a field has been set.

### GetMeta

`func (o *CustomCostsFileUploadResponse) GetMeta() CustomCostUploadResponseMeta`

GetMeta returns the Meta field if non-nil, zero value otherwise.

### GetMetaOk

`func (o *CustomCostsFileUploadResponse) GetMetaOk() (*CustomCostUploadResponseMeta, bool)`

GetMetaOk returns a tuple with the Meta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeta

`func (o *CustomCostsFileUploadResponse) SetMeta(v CustomCostUploadResponseMeta)`

SetMeta sets Meta field to given value.

### HasMeta

`func (o *CustomCostsFileUploadResponse) HasMeta() bool`

HasMeta returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


