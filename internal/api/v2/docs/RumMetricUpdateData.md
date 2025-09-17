# RumMetricUpdateData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**RumMetricUpdateAttributes**](RumMetricUpdateAttributes.md) |  | 
**Id** | Pointer to **string** | The name of the rum-based metric. | [optional] 
**Type** | [**RumMetricType**](RumMetricType.md) |  | [default to RUM_METRICS]

## Methods

### NewRumMetricUpdateData

`func NewRumMetricUpdateData(attributes RumMetricUpdateAttributes, type_ RumMetricType, ) *RumMetricUpdateData`

NewRumMetricUpdateData instantiates a new RumMetricUpdateData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRumMetricUpdateDataWithDefaults

`func NewRumMetricUpdateDataWithDefaults() *RumMetricUpdateData`

NewRumMetricUpdateDataWithDefaults instantiates a new RumMetricUpdateData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *RumMetricUpdateData) GetAttributes() RumMetricUpdateAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *RumMetricUpdateData) GetAttributesOk() (*RumMetricUpdateAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *RumMetricUpdateData) SetAttributes(v RumMetricUpdateAttributes)`

SetAttributes sets Attributes field to given value.


### GetId

`func (o *RumMetricUpdateData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *RumMetricUpdateData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *RumMetricUpdateData) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *RumMetricUpdateData) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *RumMetricUpdateData) GetType() RumMetricType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *RumMetricUpdateData) GetTypeOk() (*RumMetricType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *RumMetricUpdateData) SetType(v RumMetricType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


