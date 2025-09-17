# ServiceDefinitionV2MSTeams

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Contact** | **string** | Contact value. | 
**Name** | Pointer to **string** | Contact Microsoft Teams. | [optional] 
**Type** | [**ServiceDefinitionV2MSTeamsType**](ServiceDefinitionV2MSTeamsType.md) |  | 

## Methods

### NewServiceDefinitionV2MSTeams

`func NewServiceDefinitionV2MSTeams(contact string, type_ ServiceDefinitionV2MSTeamsType, ) *ServiceDefinitionV2MSTeams`

NewServiceDefinitionV2MSTeams instantiates a new ServiceDefinitionV2MSTeams object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewServiceDefinitionV2MSTeamsWithDefaults

`func NewServiceDefinitionV2MSTeamsWithDefaults() *ServiceDefinitionV2MSTeams`

NewServiceDefinitionV2MSTeamsWithDefaults instantiates a new ServiceDefinitionV2MSTeams object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetContact

`func (o *ServiceDefinitionV2MSTeams) GetContact() string`

GetContact returns the Contact field if non-nil, zero value otherwise.

### GetContactOk

`func (o *ServiceDefinitionV2MSTeams) GetContactOk() (*string, bool)`

GetContactOk returns a tuple with the Contact field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContact

`func (o *ServiceDefinitionV2MSTeams) SetContact(v string)`

SetContact sets Contact field to given value.


### GetName

`func (o *ServiceDefinitionV2MSTeams) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ServiceDefinitionV2MSTeams) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ServiceDefinitionV2MSTeams) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *ServiceDefinitionV2MSTeams) HasName() bool`

HasName returns a boolean if a field has been set.

### GetType

`func (o *ServiceDefinitionV2MSTeams) GetType() ServiceDefinitionV2MSTeamsType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ServiceDefinitionV2MSTeams) GetTypeOk() (*ServiceDefinitionV2MSTeamsType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ServiceDefinitionV2MSTeams) SetType(v ServiceDefinitionV2MSTeamsType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


