# DatasetAttributesRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | **string** | Name of the dataset. | 
**Principals** | **[]string** | List of access principals, formatted as &#x60;principal_type:id&#x60;. Principal can be &#39;team&#39; or &#39;role&#39;. | 
**ProductFilters** | [**[]FiltersPerProduct**](FiltersPerProduct.md) | List of product-specific filters. | 

## Methods

### NewDatasetAttributesRequest

`func NewDatasetAttributesRequest(name string, principals []string, productFilters []FiltersPerProduct, ) *DatasetAttributesRequest`

NewDatasetAttributesRequest instantiates a new DatasetAttributesRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDatasetAttributesRequestWithDefaults

`func NewDatasetAttributesRequestWithDefaults() *DatasetAttributesRequest`

NewDatasetAttributesRequestWithDefaults instantiates a new DatasetAttributesRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *DatasetAttributesRequest) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *DatasetAttributesRequest) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *DatasetAttributesRequest) SetName(v string)`

SetName sets Name field to given value.


### GetPrincipals

`func (o *DatasetAttributesRequest) GetPrincipals() []string`

GetPrincipals returns the Principals field if non-nil, zero value otherwise.

### GetPrincipalsOk

`func (o *DatasetAttributesRequest) GetPrincipalsOk() (*[]string, bool)`

GetPrincipalsOk returns a tuple with the Principals field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrincipals

`func (o *DatasetAttributesRequest) SetPrincipals(v []string)`

SetPrincipals sets Principals field to given value.


### GetProductFilters

`func (o *DatasetAttributesRequest) GetProductFilters() []FiltersPerProduct`

GetProductFilters returns the ProductFilters field if non-nil, zero value otherwise.

### GetProductFiltersOk

`func (o *DatasetAttributesRequest) GetProductFiltersOk() (*[]FiltersPerProduct, bool)`

GetProductFiltersOk returns a tuple with the ProductFilters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProductFilters

`func (o *DatasetAttributesRequest) SetProductFilters(v []FiltersPerProduct)`

SetProductFilters sets ProductFilters field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


