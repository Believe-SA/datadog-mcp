# ServiceDefinitionV2Dot1Contact

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Contact** | **string** | Contact value. | 
**Name** | Pointer to **string** | Contact Microsoft Teams. | [optional] 
**Type** | [**ServiceDefinitionV2Dot1MSTeamsType**](ServiceDefinitionV2Dot1MSTeamsType.md) |  | 

## Methods

### NewServiceDefinitionV2Dot1Contact

`func NewServiceDefinitionV2Dot1Contact(contact string, type_ ServiceDefinitionV2Dot1MSTeamsType, ) *ServiceDefinitionV2Dot1Contact`

NewServiceDefinitionV2Dot1Contact instantiates a new ServiceDefinitionV2Dot1Contact object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewServiceDefinitionV2Dot1ContactWithDefaults

`func NewServiceDefinitionV2Dot1ContactWithDefaults() *ServiceDefinitionV2Dot1Contact`

NewServiceDefinitionV2Dot1ContactWithDefaults instantiates a new ServiceDefinitionV2Dot1Contact object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetContact

`func (o *ServiceDefinitionV2Dot1Contact) GetContact() string`

GetContact returns the Contact field if non-nil, zero value otherwise.

### GetContactOk

`func (o *ServiceDefinitionV2Dot1Contact) GetContactOk() (*string, bool)`

GetContactOk returns a tuple with the Contact field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContact

`func (o *ServiceDefinitionV2Dot1Contact) SetContact(v string)`

SetContact sets Contact field to given value.


### GetName

`func (o *ServiceDefinitionV2Dot1Contact) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ServiceDefinitionV2Dot1Contact) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ServiceDefinitionV2Dot1Contact) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *ServiceDefinitionV2Dot1Contact) HasName() bool`

HasName returns a boolean if a field has been set.

### GetType

`func (o *ServiceDefinitionV2Dot1Contact) GetType() ServiceDefinitionV2Dot1MSTeamsType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ServiceDefinitionV2Dot1Contact) GetTypeOk() (*ServiceDefinitionV2Dot1MSTeamsType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ServiceDefinitionV2Dot1Contact) SetType(v ServiceDefinitionV2Dot1MSTeamsType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


