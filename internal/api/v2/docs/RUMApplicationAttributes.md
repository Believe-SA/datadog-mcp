# RUMApplicationAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ApplicationId** | **string** | ID of the RUM application. | 
**ClientToken** | **string** | Client token of the RUM application. | 
**CreatedAt** | **int64** | Timestamp in ms of the creation date. | 
**CreatedByHandle** | **string** | Handle of the creator user. | 
**Hash** | Pointer to **string** | Hash of the RUM application. Optional. | [optional] 
**IsActive** | Pointer to **bool** | Indicates if the RUM application is active. | [optional] 
**Name** | **string** | Name of the RUM application. | 
**OrgId** | **int32** | Org ID of the RUM application. | 
**ProductScales** | Pointer to [**RUMProductScales**](RUMProductScales.md) |  | [optional] 
**Type** | **string** | Type of the RUM application. Supported values are &#x60;browser&#x60;, &#x60;ios&#x60;, &#x60;android&#x60;, &#x60;react-native&#x60;, &#x60;flutter&#x60;, &#x60;roku&#x60;, &#x60;electron&#x60;, &#x60;unity&#x60;, &#x60;kotlin-multiplatform&#x60;. | 
**UpdatedAt** | **int64** | Timestamp in ms of the last update date. | 
**UpdatedByHandle** | **string** | Handle of the updater user. | 

## Methods

### NewRUMApplicationAttributes

`func NewRUMApplicationAttributes(applicationId string, clientToken string, createdAt int64, createdByHandle string, name string, orgId int32, type_ string, updatedAt int64, updatedByHandle string, ) *RUMApplicationAttributes`

NewRUMApplicationAttributes instantiates a new RUMApplicationAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRUMApplicationAttributesWithDefaults

`func NewRUMApplicationAttributesWithDefaults() *RUMApplicationAttributes`

NewRUMApplicationAttributesWithDefaults instantiates a new RUMApplicationAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetApplicationId

`func (o *RUMApplicationAttributes) GetApplicationId() string`

GetApplicationId returns the ApplicationId field if non-nil, zero value otherwise.

### GetApplicationIdOk

`func (o *RUMApplicationAttributes) GetApplicationIdOk() (*string, bool)`

GetApplicationIdOk returns a tuple with the ApplicationId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApplicationId

`func (o *RUMApplicationAttributes) SetApplicationId(v string)`

SetApplicationId sets ApplicationId field to given value.


### GetClientToken

`func (o *RUMApplicationAttributes) GetClientToken() string`

GetClientToken returns the ClientToken field if non-nil, zero value otherwise.

### GetClientTokenOk

`func (o *RUMApplicationAttributes) GetClientTokenOk() (*string, bool)`

GetClientTokenOk returns a tuple with the ClientToken field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClientToken

`func (o *RUMApplicationAttributes) SetClientToken(v string)`

SetClientToken sets ClientToken field to given value.


### GetCreatedAt

`func (o *RUMApplicationAttributes) GetCreatedAt() int64`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *RUMApplicationAttributes) GetCreatedAtOk() (*int64, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *RUMApplicationAttributes) SetCreatedAt(v int64)`

SetCreatedAt sets CreatedAt field to given value.


### GetCreatedByHandle

`func (o *RUMApplicationAttributes) GetCreatedByHandle() string`

GetCreatedByHandle returns the CreatedByHandle field if non-nil, zero value otherwise.

### GetCreatedByHandleOk

`func (o *RUMApplicationAttributes) GetCreatedByHandleOk() (*string, bool)`

GetCreatedByHandleOk returns a tuple with the CreatedByHandle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedByHandle

`func (o *RUMApplicationAttributes) SetCreatedByHandle(v string)`

SetCreatedByHandle sets CreatedByHandle field to given value.


### GetHash

`func (o *RUMApplicationAttributes) GetHash() string`

GetHash returns the Hash field if non-nil, zero value otherwise.

### GetHashOk

`func (o *RUMApplicationAttributes) GetHashOk() (*string, bool)`

GetHashOk returns a tuple with the Hash field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHash

`func (o *RUMApplicationAttributes) SetHash(v string)`

SetHash sets Hash field to given value.

### HasHash

`func (o *RUMApplicationAttributes) HasHash() bool`

HasHash returns a boolean if a field has been set.

### GetIsActive

`func (o *RUMApplicationAttributes) GetIsActive() bool`

GetIsActive returns the IsActive field if non-nil, zero value otherwise.

### GetIsActiveOk

`func (o *RUMApplicationAttributes) GetIsActiveOk() (*bool, bool)`

GetIsActiveOk returns a tuple with the IsActive field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsActive

`func (o *RUMApplicationAttributes) SetIsActive(v bool)`

SetIsActive sets IsActive field to given value.

### HasIsActive

`func (o *RUMApplicationAttributes) HasIsActive() bool`

HasIsActive returns a boolean if a field has been set.

### GetName

`func (o *RUMApplicationAttributes) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *RUMApplicationAttributes) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *RUMApplicationAttributes) SetName(v string)`

SetName sets Name field to given value.


### GetOrgId

`func (o *RUMApplicationAttributes) GetOrgId() int32`

GetOrgId returns the OrgId field if non-nil, zero value otherwise.

### GetOrgIdOk

`func (o *RUMApplicationAttributes) GetOrgIdOk() (*int32, bool)`

GetOrgIdOk returns a tuple with the OrgId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrgId

`func (o *RUMApplicationAttributes) SetOrgId(v int32)`

SetOrgId sets OrgId field to given value.


### GetProductScales

`func (o *RUMApplicationAttributes) GetProductScales() RUMProductScales`

GetProductScales returns the ProductScales field if non-nil, zero value otherwise.

### GetProductScalesOk

`func (o *RUMApplicationAttributes) GetProductScalesOk() (*RUMProductScales, bool)`

GetProductScalesOk returns a tuple with the ProductScales field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProductScales

`func (o *RUMApplicationAttributes) SetProductScales(v RUMProductScales)`

SetProductScales sets ProductScales field to given value.

### HasProductScales

`func (o *RUMApplicationAttributes) HasProductScales() bool`

HasProductScales returns a boolean if a field has been set.

### GetType

`func (o *RUMApplicationAttributes) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *RUMApplicationAttributes) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *RUMApplicationAttributes) SetType(v string)`

SetType sets Type field to given value.


### GetUpdatedAt

`func (o *RUMApplicationAttributes) GetUpdatedAt() int64`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *RUMApplicationAttributes) GetUpdatedAtOk() (*int64, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *RUMApplicationAttributes) SetUpdatedAt(v int64)`

SetUpdatedAt sets UpdatedAt field to given value.


### GetUpdatedByHandle

`func (o *RUMApplicationAttributes) GetUpdatedByHandle() string`

GetUpdatedByHandle returns the UpdatedByHandle field if non-nil, zero value otherwise.

### GetUpdatedByHandleOk

`func (o *RUMApplicationAttributes) GetUpdatedByHandleOk() (*string, bool)`

GetUpdatedByHandleOk returns a tuple with the UpdatedByHandle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedByHandle

`func (o *RUMApplicationAttributes) SetUpdatedByHandle(v string)`

SetUpdatedByHandle sets UpdatedByHandle field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


