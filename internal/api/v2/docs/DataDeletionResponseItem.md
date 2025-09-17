# DataDeletionResponseItem

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**DataDeletionResponseItemAttributes**](DataDeletionResponseItemAttributes.md) |  | 
**Id** | **string** | The ID of the created data deletion request. | 
**Type** | **string** | The type of the request created. | 

## Methods

### NewDataDeletionResponseItem

`func NewDataDeletionResponseItem(attributes DataDeletionResponseItemAttributes, id string, type_ string, ) *DataDeletionResponseItem`

NewDataDeletionResponseItem instantiates a new DataDeletionResponseItem object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDataDeletionResponseItemWithDefaults

`func NewDataDeletionResponseItemWithDefaults() *DataDeletionResponseItem`

NewDataDeletionResponseItemWithDefaults instantiates a new DataDeletionResponseItem object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *DataDeletionResponseItem) GetAttributes() DataDeletionResponseItemAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *DataDeletionResponseItem) GetAttributesOk() (*DataDeletionResponseItemAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *DataDeletionResponseItem) SetAttributes(v DataDeletionResponseItemAttributes)`

SetAttributes sets Attributes field to given value.


### GetId

`func (o *DataDeletionResponseItem) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *DataDeletionResponseItem) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *DataDeletionResponseItem) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *DataDeletionResponseItem) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *DataDeletionResponseItem) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *DataDeletionResponseItem) SetType(v string)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


