package internal

// External gems in the standard profile run inside the guest.
func (*guestFS) extension(serviceRequest) response { return nil }
