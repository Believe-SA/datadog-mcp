# AppBuilderEvent

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | Pointer to [**AppBuilderEventName**](AppBuilderEventName.md) |  | [optional] 
**Type** | Pointer to [**AppBuilderEventType**](AppBuilderEventType.md) |  | [optional] 

## Methods

### NewAppBuilderEvent

`func NewAppBuilderEvent() *AppBuilderEvent`

NewAppBuilderEvent instantiates a new AppBuilderEvent object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAppBuilderEventWithDefaults

`func NewAppBuilderEventWithDefaults() *AppBuilderEvent`

NewAppBuilderEventWithDefaults instantiates a new AppBuilderEvent object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *AppBuilderEvent) GetName() AppBuilderEventName`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *AppBuilderEvent) GetNameOk() (*AppBuilderEventName, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *AppBuilderEvent) SetName(v AppBuilderEventName)`

SetName sets Name field to given value.

### HasName

`func (o *AppBuilderEvent) HasName() bool`

HasName returns a boolean if a field has been set.

### GetType

`func (o *AppBuilderEvent) GetType() AppBuilderEventType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *AppBuilderEvent) GetTypeOk() (*AppBuilderEventType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *AppBuilderEvent) SetType(v AppBuilderEventType)`

SetType sets Type field to given value.

### HasType

`func (o *AppBuilderEvent) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


