# CustomDestinationForwardDestinationMicrosoftSentinel

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ClientId** | **string** | Client ID from the Datadog Azure integration. | 
**DataCollectionEndpoint** | **string** | Azure data collection endpoint. | 
**DataCollectionRuleId** | **string** | Azure data collection rule ID. | 
**StreamName** | **string** | Azure stream name. | 
**TenantId** | **string** | Tenant ID from the Datadog Azure integration. | 
**Type** | [**CustomDestinationForwardDestinationMicrosoftSentinelType**](CustomDestinationForwardDestinationMicrosoftSentinelType.md) |  | [default to MICROSOFT_SENTINEL]

## Methods

### NewCustomDestinationForwardDestinationMicrosoftSentinel

`func NewCustomDestinationForwardDestinationMicrosoftSentinel(clientId string, dataCollectionEndpoint string, dataCollectionRuleId string, streamName string, tenantId string, type_ CustomDestinationForwardDestinationMicrosoftSentinelType, ) *CustomDestinationForwardDestinationMicrosoftSentinel`

NewCustomDestinationForwardDestinationMicrosoftSentinel instantiates a new CustomDestinationForwardDestinationMicrosoftSentinel object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCustomDestinationForwardDestinationMicrosoftSentinelWithDefaults

`func NewCustomDestinationForwardDestinationMicrosoftSentinelWithDefaults() *CustomDestinationForwardDestinationMicrosoftSentinel`

NewCustomDestinationForwardDestinationMicrosoftSentinelWithDefaults instantiates a new CustomDestinationForwardDestinationMicrosoftSentinel object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetClientId

`func (o *CustomDestinationForwardDestinationMicrosoftSentinel) GetClientId() string`

GetClientId returns the ClientId field if non-nil, zero value otherwise.

### GetClientIdOk

`func (o *CustomDestinationForwardDestinationMicrosoftSentinel) GetClientIdOk() (*string, bool)`

GetClientIdOk returns a tuple with the ClientId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClientId

`func (o *CustomDestinationForwardDestinationMicrosoftSentinel) SetClientId(v string)`

SetClientId sets ClientId field to given value.


### GetDataCollectionEndpoint

`func (o *CustomDestinationForwardDestinationMicrosoftSentinel) GetDataCollectionEndpoint() string`

GetDataCollectionEndpoint returns the DataCollectionEndpoint field if non-nil, zero value otherwise.

### GetDataCollectionEndpointOk

`func (o *CustomDestinationForwardDestinationMicrosoftSentinel) GetDataCollectionEndpointOk() (*string, bool)`

GetDataCollectionEndpointOk returns a tuple with the DataCollectionEndpoint field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDataCollectionEndpoint

`func (o *CustomDestinationForwardDestinationMicrosoftSentinel) SetDataCollectionEndpoint(v string)`

SetDataCollectionEndpoint sets DataCollectionEndpoint field to given value.


### GetDataCollectionRuleId

`func (o *CustomDestinationForwardDestinationMicrosoftSentinel) GetDataCollectionRuleId() string`

GetDataCollectionRuleId returns the DataCollectionRuleId field if non-nil, zero value otherwise.

### GetDataCollectionRuleIdOk

`func (o *CustomDestinationForwardDestinationMicrosoftSentinel) GetDataCollectionRuleIdOk() (*string, bool)`

GetDataCollectionRuleIdOk returns a tuple with the DataCollectionRuleId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDataCollectionRuleId

`func (o *CustomDestinationForwardDestinationMicrosoftSentinel) SetDataCollectionRuleId(v string)`

SetDataCollectionRuleId sets DataCollectionRuleId field to given value.


### GetStreamName

`func (o *CustomDestinationForwardDestinationMicrosoftSentinel) GetStreamName() string`

GetStreamName returns the StreamName field if non-nil, zero value otherwise.

### GetStreamNameOk

`func (o *CustomDestinationForwardDestinationMicrosoftSentinel) GetStreamNameOk() (*string, bool)`

GetStreamNameOk returns a tuple with the StreamName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStreamName

`func (o *CustomDestinationForwardDestinationMicrosoftSentinel) SetStreamName(v string)`

SetStreamName sets StreamName field to given value.


### GetTenantId

`func (o *CustomDestinationForwardDestinationMicrosoftSentinel) GetTenantId() string`

GetTenantId returns the TenantId field if non-nil, zero value otherwise.

### GetTenantIdOk

`func (o *CustomDestinationForwardDestinationMicrosoftSentinel) GetTenantIdOk() (*string, bool)`

GetTenantIdOk returns a tuple with the TenantId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTenantId

`func (o *CustomDestinationForwardDestinationMicrosoftSentinel) SetTenantId(v string)`

SetTenantId sets TenantId field to given value.


### GetType

`func (o *CustomDestinationForwardDestinationMicrosoftSentinel) GetType() CustomDestinationForwardDestinationMicrosoftSentinelType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *CustomDestinationForwardDestinationMicrosoftSentinel) GetTypeOk() (*CustomDestinationForwardDestinationMicrosoftSentinelType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *CustomDestinationForwardDestinationMicrosoftSentinel) SetType(v CustomDestinationForwardDestinationMicrosoftSentinelType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


