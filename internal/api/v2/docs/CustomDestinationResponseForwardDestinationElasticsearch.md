# CustomDestinationResponseForwardDestinationElasticsearch

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Auth** | **map[string]interface{}** | Basic access authentication. | 
**Endpoint** | **string** | The destination for which logs will be forwarded to. Must have HTTPS scheme and forwarding back to Datadog is not allowed. | 
**IndexName** | **string** | Name of the Elasticsearch index (must follow [Elasticsearch&#39;s criteria](https://www.elastic.co/guide/en/elasticsearch/reference/8.11/indices-create-index.html#indices-create-api-path-params)). | 
**IndexRotation** | Pointer to **string** | Date pattern with US locale and UTC timezone to be appended to the index name after adding &#x60;-&#x60; (that is, &#x60;${index_name}-${indexPattern}&#x60;). You can customize the index rotation naming pattern by choosing one of these options: - Hourly: &#x60;yyyy-MM-dd-HH&#x60; (as an example, it would render: &#x60;2022-10-19-09&#x60;) - Daily: &#x60;yyyy-MM-dd&#x60; (as an example, it would render: &#x60;2022-10-19&#x60;) - Weekly: &#x60;yyyy-&#39;W&#39;ww&#x60; (as an example, it would render: &#x60;2022-W42&#x60;) - Monthly: &#x60;yyyy-MM&#x60; (as an example, it would render: &#x60;2022-10&#x60;)  If this field is missing or is blank, it means that the index name will always be the same (that is, no rotation). | [optional] 
**Type** | [**CustomDestinationResponseForwardDestinationElasticsearchType**](CustomDestinationResponseForwardDestinationElasticsearchType.md) |  | [default to ELASTICSEARCH]

## Methods

### NewCustomDestinationResponseForwardDestinationElasticsearch

`func NewCustomDestinationResponseForwardDestinationElasticsearch(auth map[string]interface{}, endpoint string, indexName string, type_ CustomDestinationResponseForwardDestinationElasticsearchType, ) *CustomDestinationResponseForwardDestinationElasticsearch`

NewCustomDestinationResponseForwardDestinationElasticsearch instantiates a new CustomDestinationResponseForwardDestinationElasticsearch object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCustomDestinationResponseForwardDestinationElasticsearchWithDefaults

`func NewCustomDestinationResponseForwardDestinationElasticsearchWithDefaults() *CustomDestinationResponseForwardDestinationElasticsearch`

NewCustomDestinationResponseForwardDestinationElasticsearchWithDefaults instantiates a new CustomDestinationResponseForwardDestinationElasticsearch object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAuth

`func (o *CustomDestinationResponseForwardDestinationElasticsearch) GetAuth() map[string]interface{}`

GetAuth returns the Auth field if non-nil, zero value otherwise.

### GetAuthOk

`func (o *CustomDestinationResponseForwardDestinationElasticsearch) GetAuthOk() (*map[string]interface{}, bool)`

GetAuthOk returns a tuple with the Auth field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuth

`func (o *CustomDestinationResponseForwardDestinationElasticsearch) SetAuth(v map[string]interface{})`

SetAuth sets Auth field to given value.


### GetEndpoint

`func (o *CustomDestinationResponseForwardDestinationElasticsearch) GetEndpoint() string`

GetEndpoint returns the Endpoint field if non-nil, zero value otherwise.

### GetEndpointOk

`func (o *CustomDestinationResponseForwardDestinationElasticsearch) GetEndpointOk() (*string, bool)`

GetEndpointOk returns a tuple with the Endpoint field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndpoint

`func (o *CustomDestinationResponseForwardDestinationElasticsearch) SetEndpoint(v string)`

SetEndpoint sets Endpoint field to given value.


### GetIndexName

`func (o *CustomDestinationResponseForwardDestinationElasticsearch) GetIndexName() string`

GetIndexName returns the IndexName field if non-nil, zero value otherwise.

### GetIndexNameOk

`func (o *CustomDestinationResponseForwardDestinationElasticsearch) GetIndexNameOk() (*string, bool)`

GetIndexNameOk returns a tuple with the IndexName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIndexName

`func (o *CustomDestinationResponseForwardDestinationElasticsearch) SetIndexName(v string)`

SetIndexName sets IndexName field to given value.


### GetIndexRotation

`func (o *CustomDestinationResponseForwardDestinationElasticsearch) GetIndexRotation() string`

GetIndexRotation returns the IndexRotation field if non-nil, zero value otherwise.

### GetIndexRotationOk

`func (o *CustomDestinationResponseForwardDestinationElasticsearch) GetIndexRotationOk() (*string, bool)`

GetIndexRotationOk returns a tuple with the IndexRotation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIndexRotation

`func (o *CustomDestinationResponseForwardDestinationElasticsearch) SetIndexRotation(v string)`

SetIndexRotation sets IndexRotation field to given value.

### HasIndexRotation

`func (o *CustomDestinationResponseForwardDestinationElasticsearch) HasIndexRotation() bool`

HasIndexRotation returns a boolean if a field has been set.

### GetType

`func (o *CustomDestinationResponseForwardDestinationElasticsearch) GetType() CustomDestinationResponseForwardDestinationElasticsearchType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *CustomDestinationResponseForwardDestinationElasticsearch) GetTypeOk() (*CustomDestinationResponseForwardDestinationElasticsearchType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *CustomDestinationResponseForwardDestinationElasticsearch) SetType(v CustomDestinationResponseForwardDestinationElasticsearchType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


