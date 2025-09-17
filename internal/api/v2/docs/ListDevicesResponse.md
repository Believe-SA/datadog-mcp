# ListDevicesResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | Pointer to [**[]DevicesListData**](DevicesListData.md) | The list devices response data. | [optional] 
**Meta** | Pointer to [**ListDevicesResponseMetadata**](ListDevicesResponseMetadata.md) |  | [optional] 

## Methods

### NewListDevicesResponse

`func NewListDevicesResponse() *ListDevicesResponse`

NewListDevicesResponse instantiates a new ListDevicesResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewListDevicesResponseWithDefaults

`func NewListDevicesResponseWithDefaults() *ListDevicesResponse`

NewListDevicesResponseWithDefaults instantiates a new ListDevicesResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *ListDevicesResponse) GetData() []DevicesListData`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *ListDevicesResponse) GetDataOk() (*[]DevicesListData, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *ListDevicesResponse) SetData(v []DevicesListData)`

SetData sets Data field to given value.

### HasData

`func (o *ListDevicesResponse) HasData() bool`

HasData returns a boolean if a field has been set.

### GetMeta

`func (o *ListDevicesResponse) GetMeta() ListDevicesResponseMetadata`

GetMeta returns the Meta field if non-nil, zero value otherwise.

### GetMetaOk

`func (o *ListDevicesResponse) GetMetaOk() (*ListDevicesResponseMetadata, bool)`

GetMetaOk returns a tuple with the Meta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeta

`func (o *ListDevicesResponse) SetMeta(v ListDevicesResponseMetadata)`

SetMeta sets Meta field to given value.

### HasMeta

`func (o *ListDevicesResponse) HasMeta() bool`

HasMeta returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


