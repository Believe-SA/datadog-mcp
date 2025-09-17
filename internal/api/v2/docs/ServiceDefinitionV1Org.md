# ServiceDefinitionV1Org

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Application** | Pointer to **string** | App feature this service supports. | [optional] 
**Team** | Pointer to **string** | Team that owns the service. | [optional] 

## Methods

### NewServiceDefinitionV1Org

`func NewServiceDefinitionV1Org() *ServiceDefinitionV1Org`

NewServiceDefinitionV1Org instantiates a new ServiceDefinitionV1Org object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewServiceDefinitionV1OrgWithDefaults

`func NewServiceDefinitionV1OrgWithDefaults() *ServiceDefinitionV1Org`

NewServiceDefinitionV1OrgWithDefaults instantiates a new ServiceDefinitionV1Org object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetApplication

`func (o *ServiceDefinitionV1Org) GetApplication() string`

GetApplication returns the Application field if non-nil, zero value otherwise.

### GetApplicationOk

`func (o *ServiceDefinitionV1Org) GetApplicationOk() (*string, bool)`

GetApplicationOk returns a tuple with the Application field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApplication

`func (o *ServiceDefinitionV1Org) SetApplication(v string)`

SetApplication sets Application field to given value.

### HasApplication

`func (o *ServiceDefinitionV1Org) HasApplication() bool`

HasApplication returns a boolean if a field has been set.

### GetTeam

`func (o *ServiceDefinitionV1Org) GetTeam() string`

GetTeam returns the Team field if non-nil, zero value otherwise.

### GetTeamOk

`func (o *ServiceDefinitionV1Org) GetTeamOk() (*string, bool)`

GetTeamOk returns a tuple with the Team field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTeam

`func (o *ServiceDefinitionV1Org) SetTeam(v string)`

SetTeam sets Team field to given value.

### HasTeam

`func (o *ServiceDefinitionV1Org) HasTeam() bool`

HasTeam returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


