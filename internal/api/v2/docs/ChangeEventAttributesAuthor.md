# ChangeEventAttributesAuthor

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | Pointer to **string** | The name of the user or system that made the change. | [optional] 
**Type** | Pointer to [**ChangeEventAttributesAuthorType**](ChangeEventAttributesAuthorType.md) |  | [optional] 

## Methods

### NewChangeEventAttributesAuthor

`func NewChangeEventAttributesAuthor() *ChangeEventAttributesAuthor`

NewChangeEventAttributesAuthor instantiates a new ChangeEventAttributesAuthor object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewChangeEventAttributesAuthorWithDefaults

`func NewChangeEventAttributesAuthorWithDefaults() *ChangeEventAttributesAuthor`

NewChangeEventAttributesAuthorWithDefaults instantiates a new ChangeEventAttributesAuthor object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *ChangeEventAttributesAuthor) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ChangeEventAttributesAuthor) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ChangeEventAttributesAuthor) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *ChangeEventAttributesAuthor) HasName() bool`

HasName returns a boolean if a field has been set.

### GetType

`func (o *ChangeEventAttributesAuthor) GetType() ChangeEventAttributesAuthorType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ChangeEventAttributesAuthor) GetTypeOk() (*ChangeEventAttributesAuthorType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ChangeEventAttributesAuthor) SetType(v ChangeEventAttributesAuthorType)`

SetType sets Type field to given value.

### HasType

`func (o *ChangeEventAttributesAuthor) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


