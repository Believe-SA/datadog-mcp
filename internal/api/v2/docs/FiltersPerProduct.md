# FiltersPerProduct

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Filters** | **[]string** | Defines the list of tag-based filters used to restrict access to telemetry data for a specific product. These filters act as access control rules. Each filter must follow the tag query syntax used by Datadog (such as &#x60;@tag.key:value&#x60;), and only one tag or attribute may be used to define the access strategy per telemetry type. | 
**Product** | **string** | Name of the product the dataset is for. Possible values are &#39;apm&#39;, &#39;rum&#39;, &#39;metrics&#39;, &#39;logs&#39;, &#39;error_tracking&#39;, and &#39;cloud_cost&#39;. | 

## Methods

### NewFiltersPerProduct

`func NewFiltersPerProduct(filters []string, product string, ) *FiltersPerProduct`

NewFiltersPerProduct instantiates a new FiltersPerProduct object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewFiltersPerProductWithDefaults

`func NewFiltersPerProductWithDefaults() *FiltersPerProduct`

NewFiltersPerProductWithDefaults instantiates a new FiltersPerProduct object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFilters

`func (o *FiltersPerProduct) GetFilters() []string`

GetFilters returns the Filters field if non-nil, zero value otherwise.

### GetFiltersOk

`func (o *FiltersPerProduct) GetFiltersOk() (*[]string, bool)`

GetFiltersOk returns a tuple with the Filters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilters

`func (o *FiltersPerProduct) SetFilters(v []string)`

SetFilters sets Filters field to given value.


### GetProduct

`func (o *FiltersPerProduct) GetProduct() string`

GetProduct returns the Product field if non-nil, zero value otherwise.

### GetProductOk

`func (o *FiltersPerProduct) GetProductOk() (*string, bool)`

GetProductOk returns a tuple with the Product field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProduct

`func (o *FiltersPerProduct) SetProduct(v string)`

SetProduct sets Product field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


