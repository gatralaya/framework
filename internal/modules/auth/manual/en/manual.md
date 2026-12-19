# Authentication Guide

The authentication module lets users sign in with a one-time code sent to their
email address.

## Sign in

1. Open `/login` and enter an email address.
2. Select **Send sign-in code**, then check the inbox for the verification code.
3. Enter the code before it expires and select **Sign in**.

## Capacity refusal

If the service temporarily cannot accept new sign-ins, the login page displays
a capacity message and asks the user to try again later. A refused attempt does
not create a new sign-in session.
