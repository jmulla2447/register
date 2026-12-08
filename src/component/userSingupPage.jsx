import React from 'react'


class UserSingupPage extends React.Component {
    state = {
        userName: '',
        password: ''
    }

    handleChange = (event) => {
        const { name, value } = event.target;
        this.setState({
            [name]: value
        });
    }

    doRegistered = async (event) => {
        event.preventDefault();
        try {
            const response = await fetch('http://localhost:8080/api/register', {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json'
                },
                body: JSON.stringify({
                    username: this.state.userName,
                    password: this.state.password
                })
            });

            const data = await response.json();

            if (!response.ok) {
                throw new Error(data.error || 'Registration failed');
            }

            console.log('Registration successful:', data);

            this.setState({
                message: data.message,
                error: '',
                userName: '',
                password: ''
            });

        } catch (error) {
            console.error('API Error:', error);

            this.setState({
                error: error.message,
                message: ''
            });
        }
    };

    render() {
        return (
            <div>
                <h1>Sign Up</h1>
                <form onSubmit={this.doRegistered}>
                    <label>  User Name :
                        <input type="text" name='userName' value={this.state.userName} onChange={this.handleChange} required />
                    </label>
                    <br />
                    <label>  Password :
                        <input type="text" name='password' value={this.state.password} onChange={this.handleChange} required />
                    </label>
                    <br />
                    <button type="submit"  > Sign Up </button>
                </form>
            </div>
        );
    }
}


//const UserSingupPage = () => <h1> Sign Up </h1> // new approach no class no extens and no render 

export default UserSingupPage;