# UpdateResourceEvaluationFiltersResponseData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**ResourceFilterAttributes**](ResourceFilterAttributes.md) |  | 
**Id** | Pointer to **string** | The &#x60;data&#x60; &#x60;id&#x60;. | [optional] 
**Type** | [**ResourceFilterRequestType**](ResourceFilterRequestType.md) |  | 

## Methods

### NewUpdateResourceEvaluationFiltersResponseData

`func NewUpdateResourceEvaluationFiltersResponseData(attributes ResourceFilterAttributes, type_ ResourceFilterRequestType, ) *UpdateResourceEvaluationFiltersResponseData`

NewUpdateResourceEvaluationFiltersResponseData instantiates a new UpdateResourceEvaluationFiltersResponseData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUpdateResourceEvaluationFiltersResponseDataWithDefaults

`func NewUpdateResourceEvaluationFiltersResponseDataWithDefaults() *UpdateResourceEvaluationFiltersResponseData`

NewUpdateResourceEvaluationFiltersResponseDataWithDefaults instantiates a new UpdateResourceEvaluationFiltersResponseData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *UpdateResourceEvaluationFiltersResponseData) GetAttributes() ResourceFilterAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *UpdateResourceEvaluationFiltersResponseData) GetAttributesOk() (*ResourceFilterAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *UpdateResourceEvaluationFiltersResponseData) SetAttributes(v ResourceFilterAttributes)`

SetAttributes sets Attributes field to given value.


### GetId

`func (o *UpdateResourceEvaluationFiltersResponseData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *UpdateResourceEvaluationFiltersResponseData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *UpdateResourceEvaluationFiltersResponseData) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *UpdateResourceEvaluationFiltersResponseData) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *UpdateResourceEvaluationFiltersResponseData) GetType() ResourceFilterRequestType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *UpdateResourceEvaluationFiltersResponseData) GetTypeOk() (*ResourceFilterRequestType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *UpdateResourceEvaluationFiltersResponseData) SetType(v ResourceFilterRequestType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


