# Component

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Events** | Pointer to [**[]AppBuilderEvent**](AppBuilderEvent.md) | Events to listen for on the UI component. | [optional] 
**Id** | Pointer to **NullableString** | The ID of the UI component. This property is deprecated; use &#x60;name&#x60; to identify individual components instead. | [optional] 
**Name** | **string** | A unique identifier for this UI component. This name is also visible in the app editor. | 
**Properties** | [**ComponentProperties**](ComponentProperties.md) |  | 
**Type** | [**ComponentType**](ComponentType.md) |  | 

## Methods

### NewComponent

`func NewComponent(name string, properties ComponentProperties, type_ ComponentType, ) *Component`

NewComponent instantiates a new Component object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewComponentWithDefaults

`func NewComponentWithDefaults() *Component`

NewComponentWithDefaults instantiates a new Component object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEvents

`func (o *Component) GetEvents() []AppBuilderEvent`

GetEvents returns the Events field if non-nil, zero value otherwise.

### GetEventsOk

`func (o *Component) GetEventsOk() (*[]AppBuilderEvent, bool)`

GetEventsOk returns a tuple with the Events field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEvents

`func (o *Component) SetEvents(v []AppBuilderEvent)`

SetEvents sets Events field to given value.

### HasEvents

`func (o *Component) HasEvents() bool`

HasEvents returns a boolean if a field has been set.

### GetId

`func (o *Component) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *Component) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *Component) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *Component) HasId() bool`

HasId returns a boolean if a field has been set.

### SetIdNil

`func (o *Component) SetIdNil(b bool)`

 SetIdNil sets the value for Id to be an explicit nil

### UnsetId
`func (o *Component) UnsetId()`

UnsetId ensures that no value is present for Id, not even an explicit nil
### GetName

`func (o *Component) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *Component) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *Component) SetName(v string)`

SetName sets Name field to given value.


### GetProperties

`func (o *Component) GetProperties() ComponentProperties`

GetProperties returns the Properties field if non-nil, zero value otherwise.

### GetPropertiesOk

`func (o *Component) GetPropertiesOk() (*ComponentProperties, bool)`

GetPropertiesOk returns a tuple with the Properties field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProperties

`func (o *Component) SetProperties(v ComponentProperties)`

SetProperties sets Properties field to given value.


### GetType

`func (o *Component) GetType() ComponentType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *Component) GetTypeOk() (*ComponentType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *Component) SetType(v ComponentType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


