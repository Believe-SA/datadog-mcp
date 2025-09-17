# RumMetricResponseData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**RumMetricResponseAttributes**](RumMetricResponseAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | The name of the rum-based metric. | [optional] 
**Type** | Pointer to [**RumMetricType**](RumMetricType.md) |  | [optional] [default to RUM_METRICS]

## Methods

### NewRumMetricResponseData

`func NewRumMetricResponseData() *RumMetricResponseData`

NewRumMetricResponseData instantiates a new RumMetricResponseData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRumMetricResponseDataWithDefaults

`func NewRumMetricResponseDataWithDefaults() *RumMetricResponseData`

NewRumMetricResponseDataWithDefaults instantiates a new RumMetricResponseData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *RumMetricResponseData) GetAttributes() RumMetricResponseAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *RumMetricResponseData) GetAttributesOk() (*RumMetricResponseAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *RumMetricResponseData) SetAttributes(v RumMetricResponseAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *RumMetricResponseData) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *RumMetricResponseData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *RumMetricResponseData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *RumMetricResponseData) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *RumMetricResponseData) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *RumMetricResponseData) GetType() RumMetricType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *RumMetricResponseData) GetTypeOk() (*RumMetricType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *RumMetricResponseData) SetType(v RumMetricType)`

SetType sets Type field to given value.

### HasType

`func (o *RumMetricResponseData) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


