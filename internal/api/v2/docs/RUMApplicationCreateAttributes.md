# RUMApplicationCreateAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | **string** | Name of the RUM application. | 
**ProductAnalyticsRetentionState** | Pointer to [**RUMProductAnalyticsRetentionState**](RUMProductAnalyticsRetentionState.md) |  | [optional] 
**RumEventProcessingState** | Pointer to [**RUMEventProcessingState**](RUMEventProcessingState.md) |  | [optional] 
**Type** | Pointer to **string** | Type of the RUM application. Supported values are &#x60;browser&#x60;, &#x60;ios&#x60;, &#x60;android&#x60;, &#x60;react-native&#x60;, &#x60;flutter&#x60;, &#x60;roku&#x60;, &#x60;electron&#x60;, &#x60;unity&#x60;, &#x60;kotlin-multiplatform&#x60;. | [optional] 

## Methods

### NewRUMApplicationCreateAttributes

`func NewRUMApplicationCreateAttributes(name string, ) *RUMApplicationCreateAttributes`

NewRUMApplicationCreateAttributes instantiates a new RUMApplicationCreateAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRUMApplicationCreateAttributesWithDefaults

`func NewRUMApplicationCreateAttributesWithDefaults() *RUMApplicationCreateAttributes`

NewRUMApplicationCreateAttributesWithDefaults instantiates a new RUMApplicationCreateAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *RUMApplicationCreateAttributes) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *RUMApplicationCreateAttributes) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *RUMApplicationCreateAttributes) SetName(v string)`

SetName sets Name field to given value.


### GetProductAnalyticsRetentionState

`func (o *RUMApplicationCreateAttributes) GetProductAnalyticsRetentionState() RUMProductAnalyticsRetentionState`

GetProductAnalyticsRetentionState returns the ProductAnalyticsRetentionState field if non-nil, zero value otherwise.

### GetProductAnalyticsRetentionStateOk

`func (o *RUMApplicationCreateAttributes) GetProductAnalyticsRetentionStateOk() (*RUMProductAnalyticsRetentionState, bool)`

GetProductAnalyticsRetentionStateOk returns a tuple with the ProductAnalyticsRetentionState field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProductAnalyticsRetentionState

`func (o *RUMApplicationCreateAttributes) SetProductAnalyticsRetentionState(v RUMProductAnalyticsRetentionState)`

SetProductAnalyticsRetentionState sets ProductAnalyticsRetentionState field to given value.

### HasProductAnalyticsRetentionState

`func (o *RUMApplicationCreateAttributes) HasProductAnalyticsRetentionState() bool`

HasProductAnalyticsRetentionState returns a boolean if a field has been set.

### GetRumEventProcessingState

`func (o *RUMApplicationCreateAttributes) GetRumEventProcessingState() RUMEventProcessingState`

GetRumEventProcessingState returns the RumEventProcessingState field if non-nil, zero value otherwise.

### GetRumEventProcessingStateOk

`func (o *RUMApplicationCreateAttributes) GetRumEventProcessingStateOk() (*RUMEventProcessingState, bool)`

GetRumEventProcessingStateOk returns a tuple with the RumEventProcessingState field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRumEventProcessingState

`func (o *RUMApplicationCreateAttributes) SetRumEventProcessingState(v RUMEventProcessingState)`

SetRumEventProcessingState sets RumEventProcessingState field to given value.

### HasRumEventProcessingState

`func (o *RUMApplicationCreateAttributes) HasRumEventProcessingState() bool`

HasRumEventProcessingState returns a boolean if a field has been set.

### GetType

`func (o *RUMApplicationCreateAttributes) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *RUMApplicationCreateAttributes) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *RUMApplicationCreateAttributes) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *RUMApplicationCreateAttributes) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


