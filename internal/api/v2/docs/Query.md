# Query

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Events** | Pointer to [**[]AppBuilderEvent**](AppBuilderEvent.md) | Events to listen for downstream of the action query. | [optional] 
**Id** | **string** | The ID of the state variable. | 
**Name** | **string** | A unique identifier for this state variable. This name is also used to access the variable&#39;s value throughout the app. | 
**Properties** | [**StateVariableProperties**](StateVariableProperties.md) |  | 
**Type** | [**StateVariableType**](StateVariableType.md) |  | [default to STATEVARIABLE]

## Methods

### NewQuery

`func NewQuery(id string, name string, properties StateVariableProperties, type_ StateVariableType, ) *Query`

NewQuery instantiates a new Query object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewQueryWithDefaults

`func NewQueryWithDefaults() *Query`

NewQueryWithDefaults instantiates a new Query object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEvents

`func (o *Query) GetEvents() []AppBuilderEvent`

GetEvents returns the Events field if non-nil, zero value otherwise.

### GetEventsOk

`func (o *Query) GetEventsOk() (*[]AppBuilderEvent, bool)`

GetEventsOk returns a tuple with the Events field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEvents

`func (o *Query) SetEvents(v []AppBuilderEvent)`

SetEvents sets Events field to given value.

### HasEvents

`func (o *Query) HasEvents() bool`

HasEvents returns a boolean if a field has been set.

### GetId

`func (o *Query) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *Query) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *Query) SetId(v string)`

SetId sets Id field to given value.


### GetName

`func (o *Query) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *Query) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *Query) SetName(v string)`

SetName sets Name field to given value.


### GetProperties

`func (o *Query) GetProperties() StateVariableProperties`

GetProperties returns the Properties field if non-nil, zero value otherwise.

### GetPropertiesOk

`func (o *Query) GetPropertiesOk() (*StateVariableProperties, bool)`

GetPropertiesOk returns a tuple with the Properties field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProperties

`func (o *Query) SetProperties(v StateVariableProperties)`

SetProperties sets Properties field to given value.


### GetType

`func (o *Query) GetType() StateVariableType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *Query) GetTypeOk() (*StateVariableType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *Query) SetType(v StateVariableType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


