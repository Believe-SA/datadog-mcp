# JSONAPIErrorItem

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Detail** | Pointer to **string** | A human-readable explanation specific to this occurrence of the error. | [optional] 
**Meta** | Pointer to **map[string]interface{}** | Non-standard meta-information about the error | [optional] 
**Source** | Pointer to [**JSONAPIErrorItemSource**](JSONAPIErrorItemSource.md) |  | [optional] 
**Status** | Pointer to **string** | Status code of the response. | [optional] 
**Title** | Pointer to **string** | Short human-readable summary of the error. | [optional] 

## Methods

### NewJSONAPIErrorItem

`func NewJSONAPIErrorItem() *JSONAPIErrorItem`

NewJSONAPIErrorItem instantiates a new JSONAPIErrorItem object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewJSONAPIErrorItemWithDefaults

`func NewJSONAPIErrorItemWithDefaults() *JSONAPIErrorItem`

NewJSONAPIErrorItemWithDefaults instantiates a new JSONAPIErrorItem object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDetail

`func (o *JSONAPIErrorItem) GetDetail() string`

GetDetail returns the Detail field if non-nil, zero value otherwise.

### GetDetailOk

`func (o *JSONAPIErrorItem) GetDetailOk() (*string, bool)`

GetDetailOk returns a tuple with the Detail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDetail

`func (o *JSONAPIErrorItem) SetDetail(v string)`

SetDetail sets Detail field to given value.

### HasDetail

`func (o *JSONAPIErrorItem) HasDetail() bool`

HasDetail returns a boolean if a field has been set.

### GetMeta

`func (o *JSONAPIErrorItem) GetMeta() map[string]interface{}`

GetMeta returns the Meta field if non-nil, zero value otherwise.

### GetMetaOk

`func (o *JSONAPIErrorItem) GetMetaOk() (*map[string]interface{}, bool)`

GetMetaOk returns a tuple with the Meta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeta

`func (o *JSONAPIErrorItem) SetMeta(v map[string]interface{})`

SetMeta sets Meta field to given value.

### HasMeta

`func (o *JSONAPIErrorItem) HasMeta() bool`

HasMeta returns a boolean if a field has been set.

### GetSource

`func (o *JSONAPIErrorItem) GetSource() JSONAPIErrorItemSource`

GetSource returns the Source field if non-nil, zero value otherwise.

### GetSourceOk

`func (o *JSONAPIErrorItem) GetSourceOk() (*JSONAPIErrorItemSource, bool)`

GetSourceOk returns a tuple with the Source field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSource

`func (o *JSONAPIErrorItem) SetSource(v JSONAPIErrorItemSource)`

SetSource sets Source field to given value.

### HasSource

`func (o *JSONAPIErrorItem) HasSource() bool`

HasSource returns a boolean if a field has been set.

### GetStatus

`func (o *JSONAPIErrorItem) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *JSONAPIErrorItem) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *JSONAPIErrorItem) SetStatus(v string)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *JSONAPIErrorItem) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetTitle

`func (o *JSONAPIErrorItem) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *JSONAPIErrorItem) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *JSONAPIErrorItem) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *JSONAPIErrorItem) HasTitle() bool`

HasTitle returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


