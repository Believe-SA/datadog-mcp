# ChangeEventCustomAttributesAuthor

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | **string** | The name of the user or system that made the change. Limited to 128 characters. | 
**Type** | [**ChangeEventCustomAttributesAuthorType**](ChangeEventCustomAttributesAuthorType.md) |  | 

## Methods

### NewChangeEventCustomAttributesAuthor

`func NewChangeEventCustomAttributesAuthor(name string, type_ ChangeEventCustomAttributesAuthorType, ) *ChangeEventCustomAttributesAuthor`

NewChangeEventCustomAttributesAuthor instantiates a new ChangeEventCustomAttributesAuthor object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewChangeEventCustomAttributesAuthorWithDefaults

`func NewChangeEventCustomAttributesAuthorWithDefaults() *ChangeEventCustomAttributesAuthor`

NewChangeEventCustomAttributesAuthorWithDefaults instantiates a new ChangeEventCustomAttributesAuthor object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *ChangeEventCustomAttributesAuthor) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ChangeEventCustomAttributesAuthor) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ChangeEventCustomAttributesAuthor) SetName(v string)`

SetName sets Name field to given value.


### GetType

`func (o *ChangeEventCustomAttributesAuthor) GetType() ChangeEventCustomAttributesAuthorType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ChangeEventCustomAttributesAuthor) GetTypeOk() (*ChangeEventCustomAttributesAuthorType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ChangeEventCustomAttributesAuthor) SetType(v ChangeEventCustomAttributesAuthorType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


