# ServiceDefinitionV2Dot1Slack

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Contact** | **string** | Slack Channel. | 
**Name** | Pointer to **string** | Contact Slack. | [optional] 
**Type** | [**ServiceDefinitionV2Dot1SlackType**](ServiceDefinitionV2Dot1SlackType.md) |  | 

## Methods

### NewServiceDefinitionV2Dot1Slack

`func NewServiceDefinitionV2Dot1Slack(contact string, type_ ServiceDefinitionV2Dot1SlackType, ) *ServiceDefinitionV2Dot1Slack`

NewServiceDefinitionV2Dot1Slack instantiates a new ServiceDefinitionV2Dot1Slack object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewServiceDefinitionV2Dot1SlackWithDefaults

`func NewServiceDefinitionV2Dot1SlackWithDefaults() *ServiceDefinitionV2Dot1Slack`

NewServiceDefinitionV2Dot1SlackWithDefaults instantiates a new ServiceDefinitionV2Dot1Slack object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetContact

`func (o *ServiceDefinitionV2Dot1Slack) GetContact() string`

GetContact returns the Contact field if non-nil, zero value otherwise.

### GetContactOk

`func (o *ServiceDefinitionV2Dot1Slack) GetContactOk() (*string, bool)`

GetContactOk returns a tuple with the Contact field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContact

`func (o *ServiceDefinitionV2Dot1Slack) SetContact(v string)`

SetContact sets Contact field to given value.


### GetName

`func (o *ServiceDefinitionV2Dot1Slack) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ServiceDefinitionV2Dot1Slack) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ServiceDefinitionV2Dot1Slack) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *ServiceDefinitionV2Dot1Slack) HasName() bool`

HasName returns a boolean if a field has been set.

### GetType

`func (o *ServiceDefinitionV2Dot1Slack) GetType() ServiceDefinitionV2Dot1SlackType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ServiceDefinitionV2Dot1Slack) GetTypeOk() (*ServiceDefinitionV2Dot1SlackType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ServiceDefinitionV2Dot1Slack) SetType(v ServiceDefinitionV2Dot1SlackType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


