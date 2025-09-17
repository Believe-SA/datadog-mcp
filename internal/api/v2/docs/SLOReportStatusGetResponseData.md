# SLOReportStatusGetResponseData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**SLOReportStatusGetResponseAttributes**](SLOReportStatusGetResponseAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | The ID of the report job. | [optional] 
**Type** | Pointer to **string** | The type of ID. | [optional] 

## Methods

### NewSLOReportStatusGetResponseData

`func NewSLOReportStatusGetResponseData() *SLOReportStatusGetResponseData`

NewSLOReportStatusGetResponseData instantiates a new SLOReportStatusGetResponseData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSLOReportStatusGetResponseDataWithDefaults

`func NewSLOReportStatusGetResponseDataWithDefaults() *SLOReportStatusGetResponseData`

NewSLOReportStatusGetResponseDataWithDefaults instantiates a new SLOReportStatusGetResponseData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *SLOReportStatusGetResponseData) GetAttributes() SLOReportStatusGetResponseAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *SLOReportStatusGetResponseData) GetAttributesOk() (*SLOReportStatusGetResponseAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *SLOReportStatusGetResponseData) SetAttributes(v SLOReportStatusGetResponseAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *SLOReportStatusGetResponseData) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *SLOReportStatusGetResponseData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *SLOReportStatusGetResponseData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *SLOReportStatusGetResponseData) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *SLOReportStatusGetResponseData) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *SLOReportStatusGetResponseData) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *SLOReportStatusGetResponseData) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *SLOReportStatusGetResponseData) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *SLOReportStatusGetResponseData) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


