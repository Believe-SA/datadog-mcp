# StateVariable

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** | The ID of the state variable. | 
**Name** | **string** | A unique identifier for this state variable. This name is also used to access the variable&#39;s value throughout the app. | 
**Properties** | [**StateVariableProperties**](StateVariableProperties.md) |  | 
**Type** | [**StateVariableType**](StateVariableType.md) |  | [default to STATEVARIABLE]

## Methods

### NewStateVariable

`func NewStateVariable(id string, name string, properties StateVariableProperties, type_ StateVariableType, ) *StateVariable`

NewStateVariable instantiates a new StateVariable object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewStateVariableWithDefaults

`func NewStateVariableWithDefaults() *StateVariable`

NewStateVariableWithDefaults instantiates a new StateVariable object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *StateVariable) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *StateVariable) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *StateVariable) SetId(v string)`

SetId sets Id field to given value.


### GetName

`func (o *StateVariable) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *StateVariable) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *StateVariable) SetName(v string)`

SetName sets Name field to given value.


### GetProperties

`func (o *StateVariable) GetProperties() StateVariableProperties`

GetProperties returns the Properties field if non-nil, zero value otherwise.

### GetPropertiesOk

`func (o *StateVariable) GetPropertiesOk() (*StateVariableProperties, bool)`

GetPropertiesOk returns a tuple with the Properties field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProperties

`func (o *StateVariable) SetProperties(v StateVariableProperties)`

SetProperties sets Properties field to given value.


### GetType

`func (o *StateVariable) GetType() StateVariableType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *StateVariable) GetTypeOk() (*StateVariableType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *StateVariable) SetType(v StateVariableType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


