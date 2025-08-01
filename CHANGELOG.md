# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added
- Initial release of go-httpx HTTP client library
- Support for all major HTTP methods (GET, POST, PUT, DELETE, PATCH)
- Automatic JSON serialization/deserialization
- Request and response interceptors
- Comprehensive configuration options
- Keep-alive connection support
- Connection pooling
- Detailed error handling with error codes
- Base URL support
- Query parameters support
- Custom headers support
- Timeout configuration
- Redirect handling
- Compression support
- TLS configuration options

### Features
- **Simple API**: Easy-to-use methods similar to Axios
- **Auto JSON**: Automatic JSON serialization/deserialization
- **Flexible Configuration**: Base URL, headers, timeouts, and more
- **Interceptors**: Request and response interceptors for middleware functionality
- **Performance**: Keep-alive connections and connection pooling
- **Error Handling**: Comprehensive error handling with detailed error information
- **Type Safety**: Full Go type safety and IDE support

### Examples
- Basic HTTP requests
- Client configuration
- Error handling
- Interceptors usage
- API client pattern
- Batch requests
- File upload
- Authentication
- Retry logic

### Documentation
- Comprehensive README with usage examples
- Detailed usage guide in docs/USAGE.md
- Working examples in examples/ directory
- API reference documentation
- Best practices guide
- Performance optimization tips

## [0.1.0] - 2024-01-XX

### Added
- Initial release
- Core HTTP client functionality
- Basic configuration options
- Error handling
- Interceptors system
- Documentation and examples 