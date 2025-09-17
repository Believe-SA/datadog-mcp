# CustomDestinationForwardDestinationElasticsearch

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Auth** | [**CustomDestinationElasticsearchDestinationAuth**](CustomDestinationElasticsearchDestinationAuth.md) |  | 
**Endpoint** | **string** | The destination for which logs will be forwarded to. Must have HTTPS scheme and forwarding back to Datadog is not allowed. | 
**IndexName** | **string** | Name of the Elasticsearch index (must follow [Elasticsearch&#39;s criteria](https://www.elastic.co/guide/en/elasticsearch/reference/8.11/indices-create-index.html#indices-create-api-path-params)). | 
**IndexRotation** | Pointer to **string** | Date pattern with US locale and UTC timezone to be appended to the index name after adding &#x60;-&#x60; (that is, &#x60;${index_name}-${indexPattern}&#x60;). You can customize the index rotation naming pattern by choosing one of these options: - Hourly: &#x60;yyyy-MM-dd-HH&#x60; (as an example, it would render: &#x60;2022-10-19-09&#x60;) - Daily: &#x60;yyyy-MM-dd&#x60; (as an example, it would render: &#x60;2022-10-19&#x60;) - Weekly: &#x60;yyyy-&#39;W&#39;ww&#x60; (as an example, it would render: &#x60;2022-W42&#x60;) - Monthly: &#x60;yyyy-MM&#x60; (as an example, it would render: &#x60;2022-10&#x60;)  If this field is missing or is blank, it means that the index name will always be the same (that is, no rotation). | [optional] 
**Type** | [**CustomDestinationForwardDestinationElasticsearchType**](CustomDestinationForwardDestinationElasticsearchType.md) |  | [default to ELASTICSEARCH]

## Methods

### NewCustomDestinationForwardDestinationElasticsearch

`func NewCustomDestinationForwardDestinationElasticsearch(auth CustomDestinationElasticsearchDestinationAuth, endpoint string, indexName string, type_ CustomDestinationForwardDestinationElasticsearchType, ) *CustomDestinationForwardDestinationElasticsearch`

NewCustomDestinationForwardDestinationElasticsearch instantiates a new CustomDestinationForwardDestinationElasticsearch object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCustomDestinationForwardDestinationElasticsearchWithDefaults

`func NewCustomDestinationForwardDestinationElasticsearchWithDefaults() *CustomDestinationForwardDestinationElasticsearch`

NewCustomDestinationForwardDestinationElasticsearchWithDefaults instantiates a new CustomDestinationForwardDestinationElasticsearch object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAuth

`func (o *CustomDestinationForwardDestinationElasticsearch) GetAuth() CustomDestinationElasticsearchDestinationAuth`

GetAuth returns the Auth field if non-nil, zero value otherwise.

### GetAuthOk

`func (o *CustomDestinationForwardDestinationElasticsearch) GetAuthOk() (*CustomDestinationElasticsearchDestinationAuth, bool)`

GetAuthOk returns a tuple with the Auth field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuth

`func (o *CustomDestinationForwardDestinationElasticsearch) SetAuth(v CustomDestinationElasticsearchDestinationAuth)`

SetAuth sets Auth field to given value.


### GetEndpoint

`func (o *CustomDestinationForwardDestinationElasticsearch) GetEndpoint() string`

GetEndpoint returns the Endpoint field if non-nil, zero value otherwise.

### GetEndpointOk

`func (o *CustomDestinationForwardDestinationElasticsearch) GetEndpointOk() (*string, bool)`

GetEndpointOk returns a tuple with the Endpoint field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndpoint

`func (o *CustomDestinationForwardDestinationElasticsearch) SetEndpoint(v string)`

SetEndpoint sets Endpoint field to given value.


### GetIndexName

`func (o *CustomDestinationForwardDestinationElasticsearch) GetIndexName() string`

GetIndexName returns the IndexName field if non-nil, zero value otherwise.

### GetIndexNameOk

`func (o *CustomDestinationForwardDestinationElasticsearch) GetIndexNameOk() (*string, bool)`

GetIndexNameOk returns a tuple with the IndexName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIndexName

`func (o *CustomDestinationForwardDestinationElasticsearch) SetIndexName(v string)`

SetIndexName sets IndexName field to given value.


### GetIndexRotation

`func (o *CustomDestinationForwardDestinationElasticsearch) GetIndexRotation() string`

GetIndexRotation returns the IndexRotation field if non-nil, zero value otherwise.

### GetIndexRotationOk

`func (o *CustomDestinationForwardDestinationElasticsearch) GetIndexRotationOk() (*string, bool)`

GetIndexRotationOk returns a tuple with the IndexRotation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIndexRotation

`func (o *CustomDestinationForwardDestinationElasticsearch) SetIndexRotation(v string)`

SetIndexRotation sets IndexRotation field to given value.

### HasIndexRotation

`func (o *CustomDestinationForwardDestinationElasticsearch) HasIndexRotation() bool`

HasIndexRotation returns a boolean if a field has been set.

### GetType

`func (o *CustomDestinationForwardDestinationElasticsearch) GetType() CustomDestinationForwardDestinationElasticsearchType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *CustomDestinationForwardDestinationElasticsearch) GetTypeOk() (*CustomDestinationForwardDestinationElasticsearchType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *CustomDestinationForwardDestinationElasticsearch) SetType(v CustomDestinationForwardDestinationElasticsearchType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


