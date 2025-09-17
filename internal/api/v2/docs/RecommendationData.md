# RecommendationData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**RecommendationAttributes**](RecommendationAttributes.md) |  | 
**Id** | Pointer to **string** | Resource identifier for the recommendation. Optional in responses. | [optional] 
**Type** | [**RecommendationType**](RecommendationType.md) |  | [default to RECOMMENDATION]

## Methods

### NewRecommendationData

`func NewRecommendationData(attributes RecommendationAttributes, type_ RecommendationType, ) *RecommendationData`

NewRecommendationData instantiates a new RecommendationData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRecommendationDataWithDefaults

`func NewRecommendationDataWithDefaults() *RecommendationData`

NewRecommendationDataWithDefaults instantiates a new RecommendationData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *RecommendationData) GetAttributes() RecommendationAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *RecommendationData) GetAttributesOk() (*RecommendationAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *RecommendationData) SetAttributes(v RecommendationAttributes)`

SetAttributes sets Attributes field to given value.


### GetId

`func (o *RecommendationData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *RecommendationData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *RecommendationData) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *RecommendationData) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *RecommendationData) GetType() RecommendationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *RecommendationData) GetTypeOk() (*RecommendationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *RecommendationData) SetType(v RecommendationType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


