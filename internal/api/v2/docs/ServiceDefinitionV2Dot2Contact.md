# ServiceDefinitionV2Dot2Contact

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Contact** | **string** | Contact value. | 
**Name** | Pointer to **string** | Contact Name. | [optional] 
**Type** | **string** | Contact type. Datadog recognizes the following types: &#x60;email&#x60;, &#x60;slack&#x60;, and &#x60;microsoft-teams&#x60;. | 

## Methods

### NewServiceDefinitionV2Dot2Contact

`func NewServiceDefinitionV2Dot2Contact(contact string, type_ string, ) *ServiceDefinitionV2Dot2Contact`

NewServiceDefinitionV2Dot2Contact instantiates a new ServiceDefinitionV2Dot2Contact object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewServiceDefinitionV2Dot2ContactWithDefaults

`func NewServiceDefinitionV2Dot2ContactWithDefaults() *ServiceDefinitionV2Dot2Contact`

NewServiceDefinitionV2Dot2ContactWithDefaults instantiates a new ServiceDefinitionV2Dot2Contact object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetContact

`func (o *ServiceDefinitionV2Dot2Contact) GetContact() string`

GetContact returns the Contact field if non-nil, zero value otherwise.

### GetContactOk

`func (o *ServiceDefinitionV2Dot2Contact) GetContactOk() (*string, bool)`

GetContactOk returns a tuple with the Contact field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContact

`func (o *ServiceDefinitionV2Dot2Contact) SetContact(v string)`

SetContact sets Contact field to given value.


### GetName

`func (o *ServiceDefinitionV2Dot2Contact) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ServiceDefinitionV2Dot2Contact) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ServiceDefinitionV2Dot2Contact) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *ServiceDefinitionV2Dot2Contact) HasName() bool`

HasName returns a boolean if a field has been set.

### GetType

`func (o *ServiceDefinitionV2Dot2Contact) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ServiceDefinitionV2Dot2Contact) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ServiceDefinitionV2Dot2Contact) SetType(v string)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


