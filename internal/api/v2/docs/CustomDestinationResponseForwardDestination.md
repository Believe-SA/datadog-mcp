# CustomDestinationResponseForwardDestination

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Auth** | **map[string]interface{}** | Basic access authentication. | 
**Endpoint** | **string** | The destination for which logs will be forwarded to. Must have HTTPS scheme and forwarding back to Datadog is not allowed. | 
**Type** | [**CustomDestinationResponseForwardDestinationMicrosoftSentinelType**](CustomDestinationResponseForwardDestinationMicrosoftSentinelType.md) |  | [default to MICROSOFT_SENTINEL]
**IndexName** | **string** | Name of the Elasticsearch index (must follow [Elasticsearch&#39;s criteria](https://www.elastic.co/guide/en/elasticsearch/reference/8.11/indices-create-index.html#indices-create-api-path-params)). | 
**IndexRotation** | Pointer to **string** | Date pattern with US locale and UTC timezone to be appended to the index name after adding &#x60;-&#x60; (that is, &#x60;${index_name}-${indexPattern}&#x60;). You can customize the index rotation naming pattern by choosing one of these options: - Hourly: &#x60;yyyy-MM-dd-HH&#x60; (as an example, it would render: &#x60;2022-10-19-09&#x60;) - Daily: &#x60;yyyy-MM-dd&#x60; (as an example, it would render: &#x60;2022-10-19&#x60;) - Weekly: &#x60;yyyy-&#39;W&#39;ww&#x60; (as an example, it would render: &#x60;2022-W42&#x60;) - Monthly: &#x60;yyyy-MM&#x60; (as an example, it would render: &#x60;2022-10&#x60;)  If this field is missing or is blank, it means that the index name will always be the same (that is, no rotation). | [optional] 
**ClientId** | **string** | Client ID from the Datadog Azure integration. | 
**DataCollectionEndpoint** | **string** | Azure data collection endpoint. | 
**DataCollectionRuleId** | **string** | Azure data collection rule ID. | 
**StreamName** | **string** | Azure stream name. | 
**TenantId** | **string** | Tenant ID from the Datadog Azure integration. | 

## Methods

### NewCustomDestinationResponseForwardDestination

`func NewCustomDestinationResponseForwardDestination(auth map[string]interface{}, endpoint string, type_ CustomDestinationResponseForwardDestinationMicrosoftSentinelType, indexName string, clientId string, dataCollectionEndpoint string, dataCollectionRuleId string, streamName string, tenantId string, ) *CustomDestinationResponseForwardDestination`

NewCustomDestinationResponseForwardDestination instantiates a new CustomDestinationResponseForwardDestination object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCustomDestinationResponseForwardDestinationWithDefaults

`func NewCustomDestinationResponseForwardDestinationWithDefaults() *CustomDestinationResponseForwardDestination`

NewCustomDestinationResponseForwardDestinationWithDefaults instantiates a new CustomDestinationResponseForwardDestination object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAuth

`func (o *CustomDestinationResponseForwardDestination) GetAuth() map[string]interface{}`

GetAuth returns the Auth field if non-nil, zero value otherwise.

### GetAuthOk

`func (o *CustomDestinationResponseForwardDestination) GetAuthOk() (*map[string]interface{}, bool)`

GetAuthOk returns a tuple with the Auth field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuth

`func (o *CustomDestinationResponseForwardDestination) SetAuth(v map[string]interface{})`

SetAuth sets Auth field to given value.


### GetEndpoint

`func (o *CustomDestinationResponseForwardDestination) GetEndpoint() string`

GetEndpoint returns the Endpoint field if non-nil, zero value otherwise.

### GetEndpointOk

`func (o *CustomDestinationResponseForwardDestination) GetEndpointOk() (*string, bool)`

GetEndpointOk returns a tuple with the Endpoint field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndpoint

`func (o *CustomDestinationResponseForwardDestination) SetEndpoint(v string)`

SetEndpoint sets Endpoint field to given value.


### GetType

`func (o *CustomDestinationResponseForwardDestination) GetType() CustomDestinationResponseForwardDestinationMicrosoftSentinelType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *CustomDestinationResponseForwardDestination) GetTypeOk() (*CustomDestinationResponseForwardDestinationMicrosoftSentinelType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *CustomDestinationResponseForwardDestination) SetType(v CustomDestinationResponseForwardDestinationMicrosoftSentinelType)`

SetType sets Type field to given value.


### GetIndexName

`func (o *CustomDestinationResponseForwardDestination) GetIndexName() string`

GetIndexName returns the IndexName field if non-nil, zero value otherwise.

### GetIndexNameOk

`func (o *CustomDestinationResponseForwardDestination) GetIndexNameOk() (*string, bool)`

GetIndexNameOk returns a tuple with the IndexName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIndexName

`func (o *CustomDestinationResponseForwardDestination) SetIndexName(v string)`

SetIndexName sets IndexName field to given value.


### GetIndexRotation

`func (o *CustomDestinationResponseForwardDestination) GetIndexRotation() string`

GetIndexRotation returns the IndexRotation field if non-nil, zero value otherwise.

### GetIndexRotationOk

`func (o *CustomDestinationResponseForwardDestination) GetIndexRotationOk() (*string, bool)`

GetIndexRotationOk returns a tuple with the IndexRotation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIndexRotation

`func (o *CustomDestinationResponseForwardDestination) SetIndexRotation(v string)`

SetIndexRotation sets IndexRotation field to given value.

### HasIndexRotation

`func (o *CustomDestinationResponseForwardDestination) HasIndexRotation() bool`

HasIndexRotation returns a boolean if a field has been set.

### GetClientId

`func (o *CustomDestinationResponseForwardDestination) GetClientId() string`

GetClientId returns the ClientId field if non-nil, zero value otherwise.

### GetClientIdOk

`func (o *CustomDestinationResponseForwardDestination) GetClientIdOk() (*string, bool)`

GetClientIdOk returns a tuple with the ClientId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClientId

`func (o *CustomDestinationResponseForwardDestination) SetClientId(v string)`

SetClientId sets ClientId field to given value.


### GetDataCollectionEndpoint

`func (o *CustomDestinationResponseForwardDestination) GetDataCollectionEndpoint() string`

GetDataCollectionEndpoint returns the DataCollectionEndpoint field if non-nil, zero value otherwise.

### GetDataCollectionEndpointOk

`func (o *CustomDestinationResponseForwardDestination) GetDataCollectionEndpointOk() (*string, bool)`

GetDataCollectionEndpointOk returns a tuple with the DataCollectionEndpoint field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDataCollectionEndpoint

`func (o *CustomDestinationResponseForwardDestination) SetDataCollectionEndpoint(v string)`

SetDataCollectionEndpoint sets DataCollectionEndpoint field to given value.


### GetDataCollectionRuleId

`func (o *CustomDestinationResponseForwardDestination) GetDataCollectionRuleId() string`

GetDataCollectionRuleId returns the DataCollectionRuleId field if non-nil, zero value otherwise.

### GetDataCollectionRuleIdOk

`func (o *CustomDestinationResponseForwardDestination) GetDataCollectionRuleIdOk() (*string, bool)`

GetDataCollectionRuleIdOk returns a tuple with the DataCollectionRuleId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDataCollectionRuleId

`func (o *CustomDestinationResponseForwardDestination) SetDataCollectionRuleId(v string)`

SetDataCollectionRuleId sets DataCollectionRuleId field to given value.


### GetStreamName

`func (o *CustomDestinationResponseForwardDestination) GetStreamName() string`

GetStreamName returns the StreamName field if non-nil, zero value otherwise.

### GetStreamNameOk

`func (o *CustomDestinationResponseForwardDestination) GetStreamNameOk() (*string, bool)`

GetStreamNameOk returns a tuple with the StreamName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStreamName

`func (o *CustomDestinationResponseForwardDestination) SetStreamName(v string)`

SetStreamName sets StreamName field to given value.


### GetTenantId

`func (o *CustomDestinationResponseForwardDestination) GetTenantId() string`

GetTenantId returns the TenantId field if non-nil, zero value otherwise.

### GetTenantIdOk

`func (o *CustomDestinationResponseForwardDestination) GetTenantIdOk() (*string, bool)`

GetTenantIdOk returns a tuple with the TenantId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTenantId

`func (o *CustomDestinationResponseForwardDestination) SetTenantId(v string)`

SetTenantId sets TenantId field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


