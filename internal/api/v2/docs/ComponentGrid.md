# ComponentGrid

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Events** | Pointer to [**[]AppBuilderEvent**](AppBuilderEvent.md) | Events to listen for on the grid component. | [optional] 
**Id** | Pointer to **string** | The ID of the grid component. This property is deprecated; use &#x60;name&#x60; to identify individual components instead. | [optional] 
**Name** | **string** | A unique identifier for this grid component. This name is also visible in the app editor. | 
**Properties** | [**ComponentGridProperties**](ComponentGridProperties.md) |  | 
**Type** | [**ComponentGridType**](ComponentGridType.md) |  | [default to GRID]

## Methods

### NewComponentGrid

`func NewComponentGrid(name string, properties ComponentGridProperties, type_ ComponentGridType, ) *ComponentGrid`

NewComponentGrid instantiates a new ComponentGrid object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewComponentGridWithDefaults

`func NewComponentGridWithDefaults() *ComponentGrid`

NewComponentGridWithDefaults instantiates a new ComponentGrid object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEvents

`func (o *ComponentGrid) GetEvents() []AppBuilderEvent`

GetEvents returns the Events field if non-nil, zero value otherwise.

### GetEventsOk

`func (o *ComponentGrid) GetEventsOk() (*[]AppBuilderEvent, bool)`

GetEventsOk returns a tuple with the Events field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEvents

`func (o *ComponentGrid) SetEvents(v []AppBuilderEvent)`

SetEvents sets Events field to given value.

### HasEvents

`func (o *ComponentGrid) HasEvents() bool`

HasEvents returns a boolean if a field has been set.

### GetId

`func (o *ComponentGrid) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ComponentGrid) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ComponentGrid) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *ComponentGrid) HasId() bool`

HasId returns a boolean if a field has been set.

### GetName

`func (o *ComponentGrid) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ComponentGrid) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ComponentGrid) SetName(v string)`

SetName sets Name field to given value.


### GetProperties

`func (o *ComponentGrid) GetProperties() ComponentGridProperties`

GetProperties returns the Properties field if non-nil, zero value otherwise.

### GetPropertiesOk

`func (o *ComponentGrid) GetPropertiesOk() (*ComponentGridProperties, bool)`

GetPropertiesOk returns a tuple with the Properties field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProperties

`func (o *ComponentGrid) SetProperties(v ComponentGridProperties)`

SetProperties sets Properties field to given value.


### GetType

`func (o *ComponentGrid) GetType() ComponentGridType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ComponentGrid) GetTypeOk() (*ComponentGridType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ComponentGrid) SetType(v ComponentGridType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


