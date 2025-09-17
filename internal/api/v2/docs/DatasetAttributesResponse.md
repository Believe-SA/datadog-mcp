# DatasetAttributesResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CreatedAt** | Pointer to **NullableTime** | Timestamp when the dataset was created. | [optional] 
**CreatedBy** | Pointer to **string** | Unique ID of the user who created the dataset. | [optional] 
**Name** | Pointer to **string** | Name of the dataset. | [optional] 
**Principals** | Pointer to **[]string** | List of access principals, formatted as &#x60;principal_type:id&#x60;. Principal can be &#39;team&#39; or &#39;role&#39;. | [optional] 
**ProductFilters** | Pointer to [**[]FiltersPerProduct**](FiltersPerProduct.md) | List of product-specific filters. | [optional] 

## Methods

### NewDatasetAttributesResponse

`func NewDatasetAttributesResponse() *DatasetAttributesResponse`

NewDatasetAttributesResponse instantiates a new DatasetAttributesResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDatasetAttributesResponseWithDefaults

`func NewDatasetAttributesResponseWithDefaults() *DatasetAttributesResponse`

NewDatasetAttributesResponseWithDefaults instantiates a new DatasetAttributesResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCreatedAt

`func (o *DatasetAttributesResponse) GetCreatedAt() time.Time`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *DatasetAttributesResponse) GetCreatedAtOk() (*time.Time, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *DatasetAttributesResponse) SetCreatedAt(v time.Time)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *DatasetAttributesResponse) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### SetCreatedAtNil

`func (o *DatasetAttributesResponse) SetCreatedAtNil(b bool)`

 SetCreatedAtNil sets the value for CreatedAt to be an explicit nil

### UnsetCreatedAt
`func (o *DatasetAttributesResponse) UnsetCreatedAt()`

UnsetCreatedAt ensures that no value is present for CreatedAt, not even an explicit nil
### GetCreatedBy

`func (o *DatasetAttributesResponse) GetCreatedBy() string`

GetCreatedBy returns the CreatedBy field if non-nil, zero value otherwise.

### GetCreatedByOk

`func (o *DatasetAttributesResponse) GetCreatedByOk() (*string, bool)`

GetCreatedByOk returns a tuple with the CreatedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedBy

`func (o *DatasetAttributesResponse) SetCreatedBy(v string)`

SetCreatedBy sets CreatedBy field to given value.

### HasCreatedBy

`func (o *DatasetAttributesResponse) HasCreatedBy() bool`

HasCreatedBy returns a boolean if a field has been set.

### GetName

`func (o *DatasetAttributesResponse) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *DatasetAttributesResponse) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *DatasetAttributesResponse) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *DatasetAttributesResponse) HasName() bool`

HasName returns a boolean if a field has been set.

### GetPrincipals

`func (o *DatasetAttributesResponse) GetPrincipals() []string`

GetPrincipals returns the Principals field if non-nil, zero value otherwise.

### GetPrincipalsOk

`func (o *DatasetAttributesResponse) GetPrincipalsOk() (*[]string, bool)`

GetPrincipalsOk returns a tuple with the Principals field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrincipals

`func (o *DatasetAttributesResponse) SetPrincipals(v []string)`

SetPrincipals sets Principals field to given value.

### HasPrincipals

`func (o *DatasetAttributesResponse) HasPrincipals() bool`

HasPrincipals returns a boolean if a field has been set.

### GetProductFilters

`func (o *DatasetAttributesResponse) GetProductFilters() []FiltersPerProduct`

GetProductFilters returns the ProductFilters field if non-nil, zero value otherwise.

### GetProductFiltersOk

`func (o *DatasetAttributesResponse) GetProductFiltersOk() (*[]FiltersPerProduct, bool)`

GetProductFiltersOk returns a tuple with the ProductFilters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProductFilters

`func (o *DatasetAttributesResponse) SetProductFilters(v []FiltersPerProduct)`

SetProductFilters sets ProductFilters field to given value.

### HasProductFilters

`func (o *DatasetAttributesResponse) HasProductFilters() bool`

HasProductFilters returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


