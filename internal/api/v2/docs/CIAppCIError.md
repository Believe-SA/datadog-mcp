# CIAppCIError

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Domain** | Pointer to [**CIAppCIErrorDomain**](CIAppCIErrorDomain.md) |  | [optional] 
**Message** | Pointer to **NullableString** | Error message. | [optional] 
**Stack** | Pointer to **NullableString** | The stack trace of the reported errors. | [optional] 
**Type** | Pointer to **NullableString** | Short description of the error type. | [optional] 

## Methods

### NewCIAppCIError

`func NewCIAppCIError() *CIAppCIError`

NewCIAppCIError instantiates a new CIAppCIError object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCIAppCIErrorWithDefaults

`func NewCIAppCIErrorWithDefaults() *CIAppCIError`

NewCIAppCIErrorWithDefaults instantiates a new CIAppCIError object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDomain

`func (o *CIAppCIError) GetDomain() CIAppCIErrorDomain`

GetDomain returns the Domain field if non-nil, zero value otherwise.

### GetDomainOk

`func (o *CIAppCIError) GetDomainOk() (*CIAppCIErrorDomain, bool)`

GetDomainOk returns a tuple with the Domain field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDomain

`func (o *CIAppCIError) SetDomain(v CIAppCIErrorDomain)`

SetDomain sets Domain field to given value.

### HasDomain

`func (o *CIAppCIError) HasDomain() bool`

HasDomain returns a boolean if a field has been set.

### GetMessage

`func (o *CIAppCIError) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *CIAppCIError) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *CIAppCIError) SetMessage(v string)`

SetMessage sets Message field to given value.

### HasMessage

`func (o *CIAppCIError) HasMessage() bool`

HasMessage returns a boolean if a field has been set.

### SetMessageNil

`func (o *CIAppCIError) SetMessageNil(b bool)`

 SetMessageNil sets the value for Message to be an explicit nil

### UnsetMessage
`func (o *CIAppCIError) UnsetMessage()`

UnsetMessage ensures that no value is present for Message, not even an explicit nil
### GetStack

`func (o *CIAppCIError) GetStack() string`

GetStack returns the Stack field if non-nil, zero value otherwise.

### GetStackOk

`func (o *CIAppCIError) GetStackOk() (*string, bool)`

GetStackOk returns a tuple with the Stack field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStack

`func (o *CIAppCIError) SetStack(v string)`

SetStack sets Stack field to given value.

### HasStack

`func (o *CIAppCIError) HasStack() bool`

HasStack returns a boolean if a field has been set.

### SetStackNil

`func (o *CIAppCIError) SetStackNil(b bool)`

 SetStackNil sets the value for Stack to be an explicit nil

### UnsetStack
`func (o *CIAppCIError) UnsetStack()`

UnsetStack ensures that no value is present for Stack, not even an explicit nil
### GetType

`func (o *CIAppCIError) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *CIAppCIError) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *CIAppCIError) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *CIAppCIError) HasType() bool`

HasType returns a boolean if a field has been set.

### SetTypeNil

`func (o *CIAppCIError) SetTypeNil(b bool)`

 SetTypeNil sets the value for Type to be an explicit nil

### UnsetType
`func (o *CIAppCIError) UnsetType()`

UnsetType ensures that no value is present for Type, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


