# ServiceDefinitionV1Contact

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Email** | Pointer to **string** | Service owner’s email. | [optional] 
**Slack** | Pointer to **string** | Service owner’s Slack channel. | [optional] 

## Methods

### NewServiceDefinitionV1Contact

`func NewServiceDefinitionV1Contact() *ServiceDefinitionV1Contact`

NewServiceDefinitionV1Contact instantiates a new ServiceDefinitionV1Contact object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewServiceDefinitionV1ContactWithDefaults

`func NewServiceDefinitionV1ContactWithDefaults() *ServiceDefinitionV1Contact`

NewServiceDefinitionV1ContactWithDefaults instantiates a new ServiceDefinitionV1Contact object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEmail

`func (o *ServiceDefinitionV1Contact) GetEmail() string`

GetEmail returns the Email field if non-nil, zero value otherwise.

### GetEmailOk

`func (o *ServiceDefinitionV1Contact) GetEmailOk() (*string, bool)`

GetEmailOk returns a tuple with the Email field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmail

`func (o *ServiceDefinitionV1Contact) SetEmail(v string)`

SetEmail sets Email field to given value.

### HasEmail

`func (o *ServiceDefinitionV1Contact) HasEmail() bool`

HasEmail returns a boolean if a field has been set.

### GetSlack

`func (o *ServiceDefinitionV1Contact) GetSlack() string`

GetSlack returns the Slack field if non-nil, zero value otherwise.

### GetSlackOk

`func (o *ServiceDefinitionV1Contact) GetSlackOk() (*string, bool)`

GetSlackOk returns a tuple with the Slack field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSlack

`func (o *ServiceDefinitionV1Contact) SetSlack(v string)`

SetSlack sets Slack field to given value.

### HasSlack

`func (o *ServiceDefinitionV1Contact) HasSlack() bool`

HasSlack returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


