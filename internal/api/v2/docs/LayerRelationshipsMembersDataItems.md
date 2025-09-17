# LayerRelationshipsMembersDataItems

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** | The unique user ID of the layer member. | 
**Type** | [**LayerRelationshipsMembersDataItemsType**](LayerRelationshipsMembersDataItemsType.md) |  | [default to MEMBERS]

## Methods

### NewLayerRelationshipsMembersDataItems

`func NewLayerRelationshipsMembersDataItems(id string, type_ LayerRelationshipsMembersDataItemsType, ) *LayerRelationshipsMembersDataItems`

NewLayerRelationshipsMembersDataItems instantiates a new LayerRelationshipsMembersDataItems object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewLayerRelationshipsMembersDataItemsWithDefaults

`func NewLayerRelationshipsMembersDataItemsWithDefaults() *LayerRelationshipsMembersDataItems`

NewLayerRelationshipsMembersDataItemsWithDefaults instantiates a new LayerRelationshipsMembersDataItems object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *LayerRelationshipsMembersDataItems) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *LayerRelationshipsMembersDataItems) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *LayerRelationshipsMembersDataItems) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *LayerRelationshipsMembersDataItems) GetType() LayerRelationshipsMembersDataItemsType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *LayerRelationshipsMembersDataItems) GetTypeOk() (*LayerRelationshipsMembersDataItemsType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *LayerRelationshipsMembersDataItems) SetType(v LayerRelationshipsMembersDataItemsType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


