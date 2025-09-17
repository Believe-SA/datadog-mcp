# ServiceDefinitionV2Dot1Email

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Contact** | **string** | Contact value. | 
**Name** | Pointer to **string** | Contact email. | [optional] 
**Type** | [**ServiceDefinitionV2Dot1EmailType**](ServiceDefinitionV2Dot1EmailType.md) |  | 

## Methods

### NewServiceDefinitionV2Dot1Email

`func NewServiceDefinitionV2Dot1Email(contact string, type_ ServiceDefinitionV2Dot1EmailType, ) *ServiceDefinitionV2Dot1Email`

NewServiceDefinitionV2Dot1Email instantiates a new ServiceDefinitionV2Dot1Email object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewServiceDefinitionV2Dot1EmailWithDefaults

`func NewServiceDefinitionV2Dot1EmailWithDefaults() *ServiceDefinitionV2Dot1Email`

NewServiceDefinitionV2Dot1EmailWithDefaults instantiates a new ServiceDefinitionV2Dot1Email object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetContact

`func (o *ServiceDefinitionV2Dot1Email) GetContact() string`

GetContact returns the Contact field if non-nil, zero value otherwise.

### GetContactOk

`func (o *ServiceDefinitionV2Dot1Email) GetContactOk() (*string, bool)`

GetContactOk returns a tuple with the Contact field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContact

`func (o *ServiceDefinitionV2Dot1Email) SetContact(v string)`

SetContact sets Contact field to given value.


### GetName

`func (o *ServiceDefinitionV2Dot1Email) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ServiceDefinitionV2Dot1Email) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ServiceDefinitionV2Dot1Email) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *ServiceDefinitionV2Dot1Email) HasName() bool`

HasName returns a boolean if a field has been set.

### GetType

`func (o *ServiceDefinitionV2Dot1Email) GetType() ServiceDefinitionV2Dot1EmailType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ServiceDefinitionV2Dot1Email) GetTypeOk() (*ServiceDefinitionV2Dot1EmailType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ServiceDefinitionV2Dot1Email) SetType(v ServiceDefinitionV2Dot1EmailType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


