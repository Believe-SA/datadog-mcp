# DowntimeCreateRequestData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**DowntimeCreateRequestAttributes**](DowntimeCreateRequestAttributes.md) |  | 
**Type** | [**DowntimeResourceType**](DowntimeResourceType.md) |  | [default to DOWNTIME]

## Methods

### NewDowntimeCreateRequestData

`func NewDowntimeCreateRequestData(attributes DowntimeCreateRequestAttributes, type_ DowntimeResourceType, ) *DowntimeCreateRequestData`

NewDowntimeCreateRequestData instantiates a new DowntimeCreateRequestData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDowntimeCreateRequestDataWithDefaults

`func NewDowntimeCreateRequestDataWithDefaults() *DowntimeCreateRequestData`

NewDowntimeCreateRequestDataWithDefaults instantiates a new DowntimeCreateRequestData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *DowntimeCreateRequestData) GetAttributes() DowntimeCreateRequestAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *DowntimeCreateRequestData) GetAttributesOk() (*DowntimeCreateRequestAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *DowntimeCreateRequestData) SetAttributes(v DowntimeCreateRequestAttributes)`

SetAttributes sets Attributes field to given value.


### GetType

`func (o *DowntimeCreateRequestData) GetType() DowntimeResourceType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *DowntimeCreateRequestData) GetTypeOk() (*DowntimeResourceType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *DowntimeCreateRequestData) SetType(v DowntimeResourceType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


