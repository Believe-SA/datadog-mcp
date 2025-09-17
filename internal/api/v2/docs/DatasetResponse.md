# DatasetResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**DatasetAttributesResponse**](DatasetAttributesResponse.md) |  | [optional] 
**Id** | Pointer to **string** | Unique identifier for the dataset. | [optional] 
**Type** | Pointer to [**DatasetType**](DatasetType.md) |  | [optional] [default to DATASET]

## Methods

### NewDatasetResponse

`func NewDatasetResponse() *DatasetResponse`

NewDatasetResponse instantiates a new DatasetResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDatasetResponseWithDefaults

`func NewDatasetResponseWithDefaults() *DatasetResponse`

NewDatasetResponseWithDefaults instantiates a new DatasetResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *DatasetResponse) GetAttributes() DatasetAttributesResponse`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *DatasetResponse) GetAttributesOk() (*DatasetAttributesResponse, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *DatasetResponse) SetAttributes(v DatasetAttributesResponse)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *DatasetResponse) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *DatasetResponse) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *DatasetResponse) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *DatasetResponse) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *DatasetResponse) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *DatasetResponse) GetType() DatasetType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *DatasetResponse) GetTypeOk() (*DatasetType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *DatasetResponse) SetType(v DatasetType)`

SetType sets Type field to given value.

### HasType

`func (o *DatasetResponse) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


