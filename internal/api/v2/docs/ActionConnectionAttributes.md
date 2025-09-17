# ActionConnectionAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Integration** | [**ActionConnectionIntegration**](ActionConnectionIntegration.md) |  | 
**Name** | **string** | Name of the connection | 

## Methods

### NewActionConnectionAttributes

`func NewActionConnectionAttributes(integration ActionConnectionIntegration, name string, ) *ActionConnectionAttributes`

NewActionConnectionAttributes instantiates a new ActionConnectionAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewActionConnectionAttributesWithDefaults

`func NewActionConnectionAttributesWithDefaults() *ActionConnectionAttributes`

NewActionConnectionAttributesWithDefaults instantiates a new ActionConnectionAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIntegration

`func (o *ActionConnectionAttributes) GetIntegration() ActionConnectionIntegration`

GetIntegration returns the Integration field if non-nil, zero value otherwise.

### GetIntegrationOk

`func (o *ActionConnectionAttributes) GetIntegrationOk() (*ActionConnectionIntegration, bool)`

GetIntegrationOk returns a tuple with the Integration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIntegration

`func (o *ActionConnectionAttributes) SetIntegration(v ActionConnectionIntegration)`

SetIntegration sets Integration field to given value.


### GetName

`func (o *ActionConnectionAttributes) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ActionConnectionAttributes) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ActionConnectionAttributes) SetName(v string)`

SetName sets Name field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


