# AssetVersion

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**First** | Pointer to **string** | Asset first version. | [optional] 
**Last** | Pointer to **string** | Asset last version. | [optional] 

## Methods

### NewAssetVersion

`func NewAssetVersion() *AssetVersion`

NewAssetVersion instantiates a new AssetVersion object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAssetVersionWithDefaults

`func NewAssetVersionWithDefaults() *AssetVersion`

NewAssetVersionWithDefaults instantiates a new AssetVersion object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFirst

`func (o *AssetVersion) GetFirst() string`

GetFirst returns the First field if non-nil, zero value otherwise.

### GetFirstOk

`func (o *AssetVersion) GetFirstOk() (*string, bool)`

GetFirstOk returns a tuple with the First field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFirst

`func (o *AssetVersion) SetFirst(v string)`

SetFirst sets First field to given value.

### HasFirst

`func (o *AssetVersion) HasFirst() bool`

HasFirst returns a boolean if a field has been set.

### GetLast

`func (o *AssetVersion) GetLast() string`

GetLast returns the Last field if non-nil, zero value otherwise.

### GetLastOk

`func (o *AssetVersion) GetLastOk() (*string, bool)`

GetLastOk returns a tuple with the Last field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLast

`func (o *AssetVersion) SetLast(v string)`

SetLast sets Last field to given value.

### HasLast

`func (o *AssetVersion) HasLast() bool`

HasLast returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


