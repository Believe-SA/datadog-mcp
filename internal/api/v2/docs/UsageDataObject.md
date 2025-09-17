# UsageDataObject

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**UsageAttributesObject**](UsageAttributesObject.md) |  | [optional] 
**Id** | Pointer to **string** | Unique ID of the response. | [optional] 
**Type** | Pointer to [**UsageTimeSeriesType**](UsageTimeSeriesType.md) |  | [optional] [default to USAGE_TIMESERIES]

## Methods

### NewUsageDataObject

`func NewUsageDataObject() *UsageDataObject`

NewUsageDataObject instantiates a new UsageDataObject object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUsageDataObjectWithDefaults

`func NewUsageDataObjectWithDefaults() *UsageDataObject`

NewUsageDataObjectWithDefaults instantiates a new UsageDataObject object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *UsageDataObject) GetAttributes() UsageAttributesObject`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *UsageDataObject) GetAttributesOk() (*UsageAttributesObject, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *UsageDataObject) SetAttributes(v UsageAttributesObject)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *UsageDataObject) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *UsageDataObject) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *UsageDataObject) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *UsageDataObject) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *UsageDataObject) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *UsageDataObject) GetType() UsageTimeSeriesType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *UsageDataObject) GetTypeOk() (*UsageTimeSeriesType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *UsageDataObject) SetType(v UsageTimeSeriesType)`

SetType sets Type field to given value.

### HasType

`func (o *UsageDataObject) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


