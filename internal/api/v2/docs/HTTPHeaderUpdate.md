# HTTPHeaderUpdate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Deleted** | Pointer to **bool** | Should the header be deleted. | [optional] 
**Name** | **string** | The &#x60;HTTPHeaderUpdate&#x60; &#x60;name&#x60;. | 
**Value** | Pointer to **string** | The &#x60;HTTPHeaderUpdate&#x60; &#x60;value&#x60;. | [optional] 

## Methods

### NewHTTPHeaderUpdate

`func NewHTTPHeaderUpdate(name string, ) *HTTPHeaderUpdate`

NewHTTPHeaderUpdate instantiates a new HTTPHeaderUpdate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHTTPHeaderUpdateWithDefaults

`func NewHTTPHeaderUpdateWithDefaults() *HTTPHeaderUpdate`

NewHTTPHeaderUpdateWithDefaults instantiates a new HTTPHeaderUpdate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDeleted

`func (o *HTTPHeaderUpdate) GetDeleted() bool`

GetDeleted returns the Deleted field if non-nil, zero value otherwise.

### GetDeletedOk

`func (o *HTTPHeaderUpdate) GetDeletedOk() (*bool, bool)`

GetDeletedOk returns a tuple with the Deleted field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeleted

`func (o *HTTPHeaderUpdate) SetDeleted(v bool)`

SetDeleted sets Deleted field to given value.

### HasDeleted

`func (o *HTTPHeaderUpdate) HasDeleted() bool`

HasDeleted returns a boolean if a field has been set.

### GetName

`func (o *HTTPHeaderUpdate) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *HTTPHeaderUpdate) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *HTTPHeaderUpdate) SetName(v string)`

SetName sets Name field to given value.


### GetValue

`func (o *HTTPHeaderUpdate) GetValue() string`

GetValue returns the Value field if non-nil, zero value otherwise.

### GetValueOk

`func (o *HTTPHeaderUpdate) GetValueOk() (*string, bool)`

GetValueOk returns a tuple with the Value field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValue

`func (o *HTTPHeaderUpdate) SetValue(v string)`

SetValue sets Value field to given value.

### HasValue

`func (o *HTTPHeaderUpdate) HasValue() bool`

HasValue returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


