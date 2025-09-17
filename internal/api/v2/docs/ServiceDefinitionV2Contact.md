# ServiceDefinitionV2Contact

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Contact** | **string** | Contact value. | 
**Name** | Pointer to **string** | Contact Microsoft Teams. | [optional] 
**Type** | [**ServiceDefinitionV2MSTeamsType**](ServiceDefinitionV2MSTeamsType.md) |  | 

## Methods

### NewServiceDefinitionV2Contact

`func NewServiceDefinitionV2Contact(contact string, type_ ServiceDefinitionV2MSTeamsType, ) *ServiceDefinitionV2Contact`

NewServiceDefinitionV2Contact instantiates a new ServiceDefinitionV2Contact object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewServiceDefinitionV2ContactWithDefaults

`func NewServiceDefinitionV2ContactWithDefaults() *ServiceDefinitionV2Contact`

NewServiceDefinitionV2ContactWithDefaults instantiates a new ServiceDefinitionV2Contact object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetContact

`func (o *ServiceDefinitionV2Contact) GetContact() string`

GetContact returns the Contact field if non-nil, zero value otherwise.

### GetContactOk

`func (o *ServiceDefinitionV2Contact) GetContactOk() (*string, bool)`

GetContactOk returns a tuple with the Contact field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContact

`func (o *ServiceDefinitionV2Contact) SetContact(v string)`

SetContact sets Contact field to given value.


### GetName

`func (o *ServiceDefinitionV2Contact) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ServiceDefinitionV2Contact) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ServiceDefinitionV2Contact) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *ServiceDefinitionV2Contact) HasName() bool`

HasName returns a boolean if a field has been set.

### GetType

`func (o *ServiceDefinitionV2Contact) GetType() ServiceDefinitionV2MSTeamsType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ServiceDefinitionV2Contact) GetTypeOk() (*ServiceDefinitionV2MSTeamsType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ServiceDefinitionV2Contact) SetType(v ServiceDefinitionV2MSTeamsType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


