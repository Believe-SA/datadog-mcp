# HTTPBody

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Content** | Pointer to **string** | Serialized body content | [optional] 
**ContentType** | Pointer to **string** | Content type of the body | [optional] 

## Methods

### NewHTTPBody

`func NewHTTPBody() *HTTPBody`

NewHTTPBody instantiates a new HTTPBody object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHTTPBodyWithDefaults

`func NewHTTPBodyWithDefaults() *HTTPBody`

NewHTTPBodyWithDefaults instantiates a new HTTPBody object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetContent

`func (o *HTTPBody) GetContent() string`

GetContent returns the Content field if non-nil, zero value otherwise.

### GetContentOk

`func (o *HTTPBody) GetContentOk() (*string, bool)`

GetContentOk returns a tuple with the Content field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContent

`func (o *HTTPBody) SetContent(v string)`

SetContent sets Content field to given value.

### HasContent

`func (o *HTTPBody) HasContent() bool`

HasContent returns a boolean if a field has been set.

### GetContentType

`func (o *HTTPBody) GetContentType() string`

GetContentType returns the ContentType field if non-nil, zero value otherwise.

### GetContentTypeOk

`func (o *HTTPBody) GetContentTypeOk() (*string, bool)`

GetContentTypeOk returns a tuple with the ContentType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContentType

`func (o *HTTPBody) SetContentType(v string)`

SetContentType sets ContentType field to given value.

### HasContentType

`func (o *HTTPBody) HasContentType() bool`

HasContentType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


