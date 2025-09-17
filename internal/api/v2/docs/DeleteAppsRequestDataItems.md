# DeleteAppsRequestDataItems

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** | The ID of the app to delete. | 
**Type** | [**AppDefinitionType**](AppDefinitionType.md) |  | [default to APPDEFINITIONS]

## Methods

### NewDeleteAppsRequestDataItems

`func NewDeleteAppsRequestDataItems(id string, type_ AppDefinitionType, ) *DeleteAppsRequestDataItems`

NewDeleteAppsRequestDataItems instantiates a new DeleteAppsRequestDataItems object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDeleteAppsRequestDataItemsWithDefaults

`func NewDeleteAppsRequestDataItemsWithDefaults() *DeleteAppsRequestDataItems`

NewDeleteAppsRequestDataItemsWithDefaults instantiates a new DeleteAppsRequestDataItems object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *DeleteAppsRequestDataItems) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *DeleteAppsRequestDataItems) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *DeleteAppsRequestDataItems) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *DeleteAppsRequestDataItems) GetType() AppDefinitionType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *DeleteAppsRequestDataItems) GetTypeOk() (*AppDefinitionType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *DeleteAppsRequestDataItems) SetType(v AppDefinitionType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


