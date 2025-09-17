# ServiceDefinitionV2Email

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Contact** | **string** | Contact value. | 
**Name** | Pointer to **string** | Contact email. | [optional] 
**Type** | [**ServiceDefinitionV2EmailType**](ServiceDefinitionV2EmailType.md) |  | 

## Methods

### NewServiceDefinitionV2Email

`func NewServiceDefinitionV2Email(contact string, type_ ServiceDefinitionV2EmailType, ) *ServiceDefinitionV2Email`

NewServiceDefinitionV2Email instantiates a new ServiceDefinitionV2Email object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewServiceDefinitionV2EmailWithDefaults

`func NewServiceDefinitionV2EmailWithDefaults() *ServiceDefinitionV2Email`

NewServiceDefinitionV2EmailWithDefaults instantiates a new ServiceDefinitionV2Email object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetContact

`func (o *ServiceDefinitionV2Email) GetContact() string`

GetContact returns the Contact field if non-nil, zero value otherwise.

### GetContactOk

`func (o *ServiceDefinitionV2Email) GetContactOk() (*string, bool)`

GetContactOk returns a tuple with the Contact field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContact

`func (o *ServiceDefinitionV2Email) SetContact(v string)`

SetContact sets Contact field to given value.


### GetName

`func (o *ServiceDefinitionV2Email) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ServiceDefinitionV2Email) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ServiceDefinitionV2Email) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *ServiceDefinitionV2Email) HasName() bool`

HasName returns a boolean if a field has been set.

### GetType

`func (o *ServiceDefinitionV2Email) GetType() ServiceDefinitionV2EmailType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ServiceDefinitionV2Email) GetTypeOk() (*ServiceDefinitionV2EmailType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ServiceDefinitionV2Email) SetType(v ServiceDefinitionV2EmailType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


