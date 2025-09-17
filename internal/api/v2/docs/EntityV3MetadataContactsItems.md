# EntityV3MetadataContactsItems

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Contact** | **string** | Contact value. | 
**Name** | Pointer to **string** | Contact name. | [optional] 
**Type** | **string** | Contact type. | 

## Methods

### NewEntityV3MetadataContactsItems

`func NewEntityV3MetadataContactsItems(contact string, type_ string, ) *EntityV3MetadataContactsItems`

NewEntityV3MetadataContactsItems instantiates a new EntityV3MetadataContactsItems object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEntityV3MetadataContactsItemsWithDefaults

`func NewEntityV3MetadataContactsItemsWithDefaults() *EntityV3MetadataContactsItems`

NewEntityV3MetadataContactsItemsWithDefaults instantiates a new EntityV3MetadataContactsItems object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetContact

`func (o *EntityV3MetadataContactsItems) GetContact() string`

GetContact returns the Contact field if non-nil, zero value otherwise.

### GetContactOk

`func (o *EntityV3MetadataContactsItems) GetContactOk() (*string, bool)`

GetContactOk returns a tuple with the Contact field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContact

`func (o *EntityV3MetadataContactsItems) SetContact(v string)`

SetContact sets Contact field to given value.


### GetName

`func (o *EntityV3MetadataContactsItems) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *EntityV3MetadataContactsItems) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *EntityV3MetadataContactsItems) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *EntityV3MetadataContactsItems) HasName() bool`

HasName returns a boolean if a field has been set.

### GetType

`func (o *EntityV3MetadataContactsItems) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *EntityV3MetadataContactsItems) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *EntityV3MetadataContactsItems) SetType(v string)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


