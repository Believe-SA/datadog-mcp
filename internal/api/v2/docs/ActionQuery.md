# ActionQuery

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Events** | Pointer to [**[]AppBuilderEvent**](AppBuilderEvent.md) | Events to listen for downstream of the action query. | [optional] 
**Id** | **string** | The ID of the action query. | 
**Name** | **string** | A unique identifier for this action query. This name is also used to access the query&#39;s result throughout the app. | 
**Properties** | [**ActionQueryProperties**](ActionQueryProperties.md) |  | 
**Type** | [**ActionQueryType**](ActionQueryType.md) |  | [default to ACTION]

## Methods

### NewActionQuery

`func NewActionQuery(id string, name string, properties ActionQueryProperties, type_ ActionQueryType, ) *ActionQuery`

NewActionQuery instantiates a new ActionQuery object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewActionQueryWithDefaults

`func NewActionQueryWithDefaults() *ActionQuery`

NewActionQueryWithDefaults instantiates a new ActionQuery object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEvents

`func (o *ActionQuery) GetEvents() []AppBuilderEvent`

GetEvents returns the Events field if non-nil, zero value otherwise.

### GetEventsOk

`func (o *ActionQuery) GetEventsOk() (*[]AppBuilderEvent, bool)`

GetEventsOk returns a tuple with the Events field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEvents

`func (o *ActionQuery) SetEvents(v []AppBuilderEvent)`

SetEvents sets Events field to given value.

### HasEvents

`func (o *ActionQuery) HasEvents() bool`

HasEvents returns a boolean if a field has been set.

### GetId

`func (o *ActionQuery) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ActionQuery) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ActionQuery) SetId(v string)`

SetId sets Id field to given value.


### GetName

`func (o *ActionQuery) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ActionQuery) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ActionQuery) SetName(v string)`

SetName sets Name field to given value.


### GetProperties

`func (o *ActionQuery) GetProperties() ActionQueryProperties`

GetProperties returns the Properties field if non-nil, zero value otherwise.

### GetPropertiesOk

`func (o *ActionQuery) GetPropertiesOk() (*ActionQueryProperties, bool)`

GetPropertiesOk returns a tuple with the Properties field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProperties

`func (o *ActionQuery) SetProperties(v ActionQueryProperties)`

SetProperties sets Properties field to given value.


### GetType

`func (o *ActionQuery) GetType() ActionQueryType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ActionQuery) GetTypeOk() (*ActionQueryType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ActionQuery) SetType(v ActionQueryType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


