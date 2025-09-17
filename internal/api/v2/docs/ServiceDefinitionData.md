# ServiceDefinitionData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**ServiceDefinitionDataAttributes**](ServiceDefinitionDataAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | Service definition id. | [optional] 
**Type** | Pointer to **string** | Service definition type. | [optional] 

## Methods

### NewServiceDefinitionData

`func NewServiceDefinitionData() *ServiceDefinitionData`

NewServiceDefinitionData instantiates a new ServiceDefinitionData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewServiceDefinitionDataWithDefaults

`func NewServiceDefinitionDataWithDefaults() *ServiceDefinitionData`

NewServiceDefinitionDataWithDefaults instantiates a new ServiceDefinitionData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *ServiceDefinitionData) GetAttributes() ServiceDefinitionDataAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *ServiceDefinitionData) GetAttributesOk() (*ServiceDefinitionDataAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *ServiceDefinitionData) SetAttributes(v ServiceDefinitionDataAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *ServiceDefinitionData) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *ServiceDefinitionData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ServiceDefinitionData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ServiceDefinitionData) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *ServiceDefinitionData) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *ServiceDefinitionData) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ServiceDefinitionData) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ServiceDefinitionData) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *ServiceDefinitionData) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


