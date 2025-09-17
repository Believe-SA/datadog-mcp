# DeleteAppsResponseDataItems

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** | The ID of the deleted app. | 
**Type** | [**AppDefinitionType**](AppDefinitionType.md) |  | [default to APPDEFINITIONS]

## Methods

### NewDeleteAppsResponseDataItems

`func NewDeleteAppsResponseDataItems(id string, type_ AppDefinitionType, ) *DeleteAppsResponseDataItems`

NewDeleteAppsResponseDataItems instantiates a new DeleteAppsResponseDataItems object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDeleteAppsResponseDataItemsWithDefaults

`func NewDeleteAppsResponseDataItemsWithDefaults() *DeleteAppsResponseDataItems`

NewDeleteAppsResponseDataItemsWithDefaults instantiates a new DeleteAppsResponseDataItems object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *DeleteAppsResponseDataItems) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *DeleteAppsResponseDataItems) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *DeleteAppsResponseDataItems) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *DeleteAppsResponseDataItems) GetType() AppDefinitionType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *DeleteAppsResponseDataItems) GetTypeOk() (*AppDefinitionType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *DeleteAppsResponseDataItems) SetType(v AppDefinitionType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


