package listeners

import laravel "go.laravel.com"

var All = []laravel.Listener{
	laravel.Listen(HandleExample),
	laravel.Listen(SendRegistrationVerification),
	laravel.Listen(SendChangedEmailVerification),
}
