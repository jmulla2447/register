import { render, screen, fireEvent } from '@testing-library/react';
import '@testing-library/jest-dom/vitest';
import UserLoginPage from './userSingupPage.jsx';
import { describe, it, expect, afterEach, vi } from 'vitest';

describe('UserLoginPage', () => {

  describe('Layout', () => {


    it("had a header", () => {
      const { container } = render(<UserLoginPage />);
      const header = container.querySelector('h1');
      expect(header).toHaveTextContent('Sign Up');
    });


    it("has a user name input", () => {
      render(<UserLoginPage />);
      expect(screen.getByLabelText(/user name/i)).toBeInTheDocument();
    });

    it("has a user password", () => {
      render(<UserLoginPage />);
      expect(screen.getByLabelText(/password/i)).toBeInTheDocument();
    });


    it("has a user password", () => {
      render(<UserLoginPage />);
      expect(screen.getByRole('button', { name: 'Sign Up' })).toBeInTheDocument();
    });

    describe('Intrections', () => {
      afterEach(() => {
        vi.resetAllMocks();
      });

      it('show what the user types in the user name feild', () => {

        render(<UserLoginPage />);
        const userinput = screen.getByLabelText(/user name/i);
        //console.log(userinput);
        fireEvent.change(userinput, { target: { value: 'Test' } });

        expect(userinput).toHaveValue('Test')

      });

      it('show what the passowrd in the password feild', () => {
        render(<UserLoginPage />);
        const passwordinput = screen.getByLabelText('Password :');
        fireEvent.change(passwordinput, { target: { value: 'Test' } });
        console.log(passwordinput)
        expect(passwordinput).toHaveValue('Test');
      });

    });

  });
});