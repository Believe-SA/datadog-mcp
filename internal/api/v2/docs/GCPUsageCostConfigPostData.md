# GCPUsageCostConfigPostData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**GCPUsageCostConfigPostRequestAttributes**](GCPUsageCostConfigPostRequestAttributes.md) |  | 
**Type** | [**GCPUsageCostConfigPostRequestType**](GCPUsageCostConfigPostRequestType.md) |  | [default to GCP_USAGE_COST_CONFIG_POST_REQUEST]

## Methods

### NewGCPUsageCostConfigPostData

`func NewGCPUsageCostConfigPostData(attributes GCPUsageCostConfigPostRequestAttributes, type_ GCPUsageCostConfigPostRequestType, ) *GCPUsageCostConfigPostData`

NewGCPUsageCostConfigPostData instantiates a new GCPUsageCostConfigPostData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGCPUsageCostConfigPostDataWithDefaults

`func NewGCPUsageCostConfigPostDataWithDefaults() *GCPUsageCostConfigPostData`

NewGCPUsageCostConfigPostDataWithDefaults instantiates a new GCPUsageCostConfigPostData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *GCPUsageCostConfigPostData) GetAttributes() GCPUsageCostConfigPostRequestAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *GCPUsageCostConfigPostData) GetAttributesOk() (*GCPUsageCostConfigPostRequestAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *GCPUsageCostConfigPostData) SetAttributes(v GCPUsageCostConfigPostRequestAttributes)`

SetAttributes sets Attributes field to given value.


### GetType

`func (o *GCPUsageCostConfigPostData) GetType() GCPUsageCostConfigPostRequestType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *GCPUsageCostConfigPostData) GetTypeOk() (*GCPUsageCostConfigPostRequestType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *GCPUsageCostConfigPostData) SetType(v GCPUsageCostConfigPostRequestType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


