# DowntimeUpdateRequestData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**DowntimeUpdateRequestAttributes**](DowntimeUpdateRequestAttributes.md) |  | 
**Id** | **string** | ID of this downtime. | 
**Type** | [**DowntimeResourceType**](DowntimeResourceType.md) |  | [default to DOWNTIME]

## Methods

### NewDowntimeUpdateRequestData

`func NewDowntimeUpdateRequestData(attributes DowntimeUpdateRequestAttributes, id string, type_ DowntimeResourceType, ) *DowntimeUpdateRequestData`

NewDowntimeUpdateRequestData instantiates a new DowntimeUpdateRequestData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDowntimeUpdateRequestDataWithDefaults

`func NewDowntimeUpdateRequestDataWithDefaults() *DowntimeUpdateRequestData`

NewDowntimeUpdateRequestDataWithDefaults instantiates a new DowntimeUpdateRequestData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *DowntimeUpdateRequestData) GetAttributes() DowntimeUpdateRequestAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *DowntimeUpdateRequestData) GetAttributesOk() (*DowntimeUpdateRequestAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *DowntimeUpdateRequestData) SetAttributes(v DowntimeUpdateRequestAttributes)`

SetAttributes sets Attributes field to given value.


### GetId

`func (o *DowntimeUpdateRequestData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *DowntimeUpdateRequestData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *DowntimeUpdateRequestData) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *DowntimeUpdateRequestData) GetType() DowntimeResourceType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *DowntimeUpdateRequestData) GetTypeOk() (*DowntimeResourceType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *DowntimeUpdateRequestData) SetType(v DowntimeResourceType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


