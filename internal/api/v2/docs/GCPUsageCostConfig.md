# GCPUsageCostConfig

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**GCPUsageCostConfigAttributes**](GCPUsageCostConfigAttributes.md) |  | 
**Id** | Pointer to **string** | The ID of the GCP Usage Cost config. | [optional] 
**Type** | [**GCPUsageCostConfigType**](GCPUsageCostConfigType.md) |  | [default to GCP_UC_CONFIG]

## Methods

### NewGCPUsageCostConfig

`func NewGCPUsageCostConfig(attributes GCPUsageCostConfigAttributes, type_ GCPUsageCostConfigType, ) *GCPUsageCostConfig`

NewGCPUsageCostConfig instantiates a new GCPUsageCostConfig object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGCPUsageCostConfigWithDefaults

`func NewGCPUsageCostConfigWithDefaults() *GCPUsageCostConfig`

NewGCPUsageCostConfigWithDefaults instantiates a new GCPUsageCostConfig object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *GCPUsageCostConfig) GetAttributes() GCPUsageCostConfigAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *GCPUsageCostConfig) GetAttributesOk() (*GCPUsageCostConfigAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *GCPUsageCostConfig) SetAttributes(v GCPUsageCostConfigAttributes)`

SetAttributes sets Attributes field to given value.


### GetId

`func (o *GCPUsageCostConfig) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *GCPUsageCostConfig) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *GCPUsageCostConfig) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *GCPUsageCostConfig) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *GCPUsageCostConfig) GetType() GCPUsageCostConfigType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *GCPUsageCostConfig) GetTypeOk() (*GCPUsageCostConfigType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *GCPUsageCostConfig) SetType(v GCPUsageCostConfigType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


