# SpansAggregateBucket

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**SpansAggregateBucketAttributes**](SpansAggregateBucketAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | ID of the spans aggregate. | [optional] 
**Type** | Pointer to [**SpansAggregateBucketType**](SpansAggregateBucketType.md) |  | [optional] 

## Methods

### NewSpansAggregateBucket

`func NewSpansAggregateBucket() *SpansAggregateBucket`

NewSpansAggregateBucket instantiates a new SpansAggregateBucket object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSpansAggregateBucketWithDefaults

`func NewSpansAggregateBucketWithDefaults() *SpansAggregateBucket`

NewSpansAggregateBucketWithDefaults instantiates a new SpansAggregateBucket object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *SpansAggregateBucket) GetAttributes() SpansAggregateBucketAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *SpansAggregateBucket) GetAttributesOk() (*SpansAggregateBucketAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *SpansAggregateBucket) SetAttributes(v SpansAggregateBucketAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *SpansAggregateBucket) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *SpansAggregateBucket) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *SpansAggregateBucket) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *SpansAggregateBucket) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *SpansAggregateBucket) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *SpansAggregateBucket) GetType() SpansAggregateBucketType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *SpansAggregateBucket) GetTypeOk() (*SpansAggregateBucketType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *SpansAggregateBucket) SetType(v SpansAggregateBucketType)`

SetType sets Type field to given value.

### HasType

`func (o *SpansAggregateBucket) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


