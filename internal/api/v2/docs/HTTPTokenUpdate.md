# HTTPTokenUpdate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Deleted** | Pointer to **bool** | Should the header be deleted. | [optional] 
**Name** | **string** | The &#x60;HTTPToken&#x60; &#x60;name&#x60;. | 
**Type** | [**TokenType**](TokenType.md) |  | 
**Value** | **string** | The &#x60;HTTPToken&#x60; &#x60;value&#x60;. | 

## Methods

### NewHTTPTokenUpdate

`func NewHTTPTokenUpdate(name string, type_ TokenType, value string, ) *HTTPTokenUpdate`

NewHTTPTokenUpdate instantiates a new HTTPTokenUpdate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHTTPTokenUpdateWithDefaults

`func NewHTTPTokenUpdateWithDefaults() *HTTPTokenUpdate`

NewHTTPTokenUpdateWithDefaults instantiates a new HTTPTokenUpdate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDeleted

`func (o *HTTPTokenUpdate) GetDeleted() bool`

GetDeleted returns the Deleted field if non-nil, zero value otherwise.

### GetDeletedOk

`func (o *HTTPTokenUpdate) GetDeletedOk() (*bool, bool)`

GetDeletedOk returns a tuple with the Deleted field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeleted

`func (o *HTTPTokenUpdate) SetDeleted(v bool)`

SetDeleted sets Deleted field to given value.

### HasDeleted

`func (o *HTTPTokenUpdate) HasDeleted() bool`

HasDeleted returns a boolean if a field has been set.

### GetName

`func (o *HTTPTokenUpdate) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *HTTPTokenUpdate) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *HTTPTokenUpdate) SetName(v string)`

SetName sets Name field to given value.


### GetType

`func (o *HTTPTokenUpdate) GetType() TokenType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *HTTPTokenUpdate) GetTypeOk() (*TokenType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *HTTPTokenUpdate) SetType(v TokenType)`

SetType sets Type field to given value.


### GetValue

`func (o *HTTPTokenUpdate) GetValue() string`

GetValue returns the Value field if non-nil, zero value otherwise.

### GetValueOk

`func (o *HTTPTokenUpdate) GetValueOk() (*string, bool)`

GetValueOk returns a tuple with the Value field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValue

`func (o *HTTPTokenUpdate) SetValue(v string)`

SetValue sets Value field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


