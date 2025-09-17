# CodeLocation

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**FilePath** | Pointer to **string** | Vulnerability location file path. | [optional] 
**Location** | **string** | Vulnerability extracted location. | 
**Method** | Pointer to **string** | Vulnerability location method. | [optional] 

## Methods

### NewCodeLocation

`func NewCodeLocation(location string, ) *CodeLocation`

NewCodeLocation instantiates a new CodeLocation object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCodeLocationWithDefaults

`func NewCodeLocationWithDefaults() *CodeLocation`

NewCodeLocationWithDefaults instantiates a new CodeLocation object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFilePath

`func (o *CodeLocation) GetFilePath() string`

GetFilePath returns the FilePath field if non-nil, zero value otherwise.

### GetFilePathOk

`func (o *CodeLocation) GetFilePathOk() (*string, bool)`

GetFilePathOk returns a tuple with the FilePath field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilePath

`func (o *CodeLocation) SetFilePath(v string)`

SetFilePath sets FilePath field to given value.

### HasFilePath

`func (o *CodeLocation) HasFilePath() bool`

HasFilePath returns a boolean if a field has been set.

### GetLocation

`func (o *CodeLocation) GetLocation() string`

GetLocation returns the Location field if non-nil, zero value otherwise.

### GetLocationOk

`func (o *CodeLocation) GetLocationOk() (*string, bool)`

GetLocationOk returns a tuple with the Location field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocation

`func (o *CodeLocation) SetLocation(v string)`

SetLocation sets Location field to given value.


### GetMethod

`func (o *CodeLocation) GetMethod() string`

GetMethod returns the Method field if non-nil, zero value otherwise.

### GetMethodOk

`func (o *CodeLocation) GetMethodOk() (*string, bool)`

GetMethodOk returns a tuple with the Method field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMethod

`func (o *CodeLocation) SetMethod(v string)`

SetMethod sets Method field to given value.

### HasMethod

`func (o *CodeLocation) HasMethod() bool`

HasMethod returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


