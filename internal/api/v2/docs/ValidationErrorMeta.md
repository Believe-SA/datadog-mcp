# ValidationErrorMeta

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Field** | Pointer to **string** | The field name that caused the error. | [optional] 
**Id** | Pointer to **string** | The ID of the component in which the error occurred. | [optional] 
**Message** | **string** | The detailed error message. | 

## Methods

### NewValidationErrorMeta

`func NewValidationErrorMeta(message string, ) *ValidationErrorMeta`

NewValidationErrorMeta instantiates a new ValidationErrorMeta object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewValidationErrorMetaWithDefaults

`func NewValidationErrorMetaWithDefaults() *ValidationErrorMeta`

NewValidationErrorMetaWithDefaults instantiates a new ValidationErrorMeta object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetField

`func (o *ValidationErrorMeta) GetField() string`

GetField returns the Field field if non-nil, zero value otherwise.

### GetFieldOk

`func (o *ValidationErrorMeta) GetFieldOk() (*string, bool)`

GetFieldOk returns a tuple with the Field field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetField

`func (o *ValidationErrorMeta) SetField(v string)`

SetField sets Field field to given value.

### HasField

`func (o *ValidationErrorMeta) HasField() bool`

HasField returns a boolean if a field has been set.

### GetId

`func (o *ValidationErrorMeta) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ValidationErrorMeta) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ValidationErrorMeta) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *ValidationErrorMeta) HasId() bool`

HasId returns a boolean if a field has been set.

### GetMessage

`func (o *ValidationErrorMeta) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *ValidationErrorMeta) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *ValidationErrorMeta) SetMessage(v string)`

SetMessage sets Message field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


