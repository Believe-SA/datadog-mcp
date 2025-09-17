# JSONAPIErrorItemSource

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Header** | Pointer to **string** | A string indicating the name of a single request header which caused the error. | [optional] 
**Parameter** | Pointer to **string** | A string indicating which URI query parameter caused the error. | [optional] 
**Pointer** | Pointer to **string** | A JSON pointer to the value in the request document that caused the error. | [optional] 

## Methods

### NewJSONAPIErrorItemSource

`func NewJSONAPIErrorItemSource() *JSONAPIErrorItemSource`

NewJSONAPIErrorItemSource instantiates a new JSONAPIErrorItemSource object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewJSONAPIErrorItemSourceWithDefaults

`func NewJSONAPIErrorItemSourceWithDefaults() *JSONAPIErrorItemSource`

NewJSONAPIErrorItemSourceWithDefaults instantiates a new JSONAPIErrorItemSource object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetHeader

`func (o *JSONAPIErrorItemSource) GetHeader() string`

GetHeader returns the Header field if non-nil, zero value otherwise.

### GetHeaderOk

`func (o *JSONAPIErrorItemSource) GetHeaderOk() (*string, bool)`

GetHeaderOk returns a tuple with the Header field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHeader

`func (o *JSONAPIErrorItemSource) SetHeader(v string)`

SetHeader sets Header field to given value.

### HasHeader

`func (o *JSONAPIErrorItemSource) HasHeader() bool`

HasHeader returns a boolean if a field has been set.

### GetParameter

`func (o *JSONAPIErrorItemSource) GetParameter() string`

GetParameter returns the Parameter field if non-nil, zero value otherwise.

### GetParameterOk

`func (o *JSONAPIErrorItemSource) GetParameterOk() (*string, bool)`

GetParameterOk returns a tuple with the Parameter field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParameter

`func (o *JSONAPIErrorItemSource) SetParameter(v string)`

SetParameter sets Parameter field to given value.

### HasParameter

`func (o *JSONAPIErrorItemSource) HasParameter() bool`

HasParameter returns a boolean if a field has been set.

### GetPointer

`func (o *JSONAPIErrorItemSource) GetPointer() string`

GetPointer returns the Pointer field if non-nil, zero value otherwise.

### GetPointerOk

`func (o *JSONAPIErrorItemSource) GetPointerOk() (*string, bool)`

GetPointerOk returns a tuple with the Pointer field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPointer

`func (o *JSONAPIErrorItemSource) SetPointer(v string)`

SetPointer sets Pointer field to given value.

### HasPointer

`func (o *JSONAPIErrorItemSource) HasPointer() bool`

HasPointer returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


