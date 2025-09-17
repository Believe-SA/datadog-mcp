# RumMetricCreateData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**RumMetricCreateAttributes**](RumMetricCreateAttributes.md) |  | 
**Id** | **string** | The name of the rum-based metric. | 
**Type** | [**RumMetricType**](RumMetricType.md) |  | [default to RUM_METRICS]

## Methods

### NewRumMetricCreateData

`func NewRumMetricCreateData(attributes RumMetricCreateAttributes, id string, type_ RumMetricType, ) *RumMetricCreateData`

NewRumMetricCreateData instantiates a new RumMetricCreateData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRumMetricCreateDataWithDefaults

`func NewRumMetricCreateDataWithDefaults() *RumMetricCreateData`

NewRumMetricCreateDataWithDefaults instantiates a new RumMetricCreateData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *RumMetricCreateData) GetAttributes() RumMetricCreateAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *RumMetricCreateData) GetAttributesOk() (*RumMetricCreateAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *RumMetricCreateData) SetAttributes(v RumMetricCreateAttributes)`

SetAttributes sets Attributes field to given value.


### GetId

`func (o *RumMetricCreateData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *RumMetricCreateData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *RumMetricCreateData) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *RumMetricCreateData) GetType() RumMetricType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *RumMetricCreateData) GetTypeOk() (*RumMetricType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *RumMetricCreateData) SetType(v RumMetricType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


