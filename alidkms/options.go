package alidkms

import (
	"strconv"

	wrapping "github.com/openbao/go-kms-wrapping/v2"
)

// getOpts iterates the inbound Options and returns a struct
func getOpts(opt ...wrapping.Option) (*options, error) {
	// First, separate out options into local and global
	opts := getDefaultOptions()
	var wrappingOptions []wrapping.Option
	var localOptions []OptionFunc
	for _, o := range opt {
		if o == nil {
			continue
		}
		iface := o()
		switch to := iface.(type) {
		case wrapping.OptionFunc:
			wrappingOptions = append(wrappingOptions, o)
		case OptionFunc:
			localOptions = append(localOptions, to)
		}
	}

	// Parse the global options
	var err error
	opts.Options, err = wrapping.GetOpts(wrappingOptions...)
	if err != nil {
		return nil, err
	}

	// Don't ever return blank options
	if opts.Options == nil {
		opts.Options = new(wrapping.Options)
	}

	// Local options can be provided either via the WithConfigMap field
	// (for over the plugin barrier or embedding) or via local option functions
	// (for embedding). First pull from the option.
	if opts.WithConfigMap != nil {
		for k, v := range opts.WithConfigMap {
			switch k {
			case "kms_key_id": // deprecated backend-specific value, set global
				opts.WithKeyId = v
			case "region":
				opts.withRegion = v
			case "endpoint":
				opts.withEndpoint = v
			case "ca":
				opts.withCa = v
			case "client_key":
				opts.withClientKey = v
			case "password":
				opts.withPassword = v
			case "ignore_ssl":
				if b, err := strconv.ParseBool(v); err == nil && b {
					opts.withIgnoreSsl = true
				}
			}
		}
	}

	// Now run the local options functions. This may overwrite options set by
	// the options above.
	for _, o := range localOptions {
		if o != nil {
			if err := o(&opts); err != nil {
				return nil, err
			}
		}
	}

	if err := wrapping.ParsePaths(&opts.withCa, &opts.withClientKey, &opts.withPassword); err != nil {
		return nil, err
	}

	return &opts, nil
}

type OptionFunc func(*options) error

type options struct {
	*wrapping.Options

	withRegion    string
	withEndpoint  string
	withCa        string
	withClientKey string
	withPassword  string
	withIgnoreSsl bool
}

func getDefaultOptions() options {
	return options{
		withRegion:    "cn-beijing",
		withIgnoreSsl: false,
	}
}

func WithRegion(with string) wrapping.Option {
	return func() interface{} {
		return OptionFunc(func(o *options) error {
			o.withRegion = with
			return nil
		})
	}
}

func WithEndpoint(with string) wrapping.Option {
	return func() interface{} {
		return OptionFunc(func(o *options) error {
			o.withEndpoint = with
			return nil
		})
	}
}

func WithCa(with string) wrapping.Option {
	return func() interface{} {
		return OptionFunc(func(o *options) error {
			o.withCa = with
			return nil
		})
	}
}

func WithClientKey(with string) wrapping.Option {
	return func() interface{} {
		return OptionFunc(func(o *options) error {
			o.withClientKey = with
			return nil
		})
	}
}

func WithPassword(with string) wrapping.Option {
	return func() interface{} {
		return OptionFunc(func(o *options) error {
			o.withPassword = with
			return nil
		})
	}
}

func WithIgnoreSsl(with bool) wrapping.Option {
	return func() interface{} {
		return OptionFunc(func(o *options) error {
			o.withIgnoreSsl = with
			return nil
		})
	}
}
