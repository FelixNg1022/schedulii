import type { ReactElement } from "react";
import { useState } from "react";
import { useNavigate } from "react-router-dom";
import { AuthContext } from "./AuthContext";
import type AppContextDataType from "./AuthContextDataType";
import type AuthProviderPropsType from "./AuthProviderPropsType";

const AuthProvider = ({ children }: AuthProviderPropsType): ReactElement => {
    const [token, setToken] = useState<string | null>(null);
    const navigate = useNavigate();

    const handleLogin = async (): Promise<void> => {
        const response: Response = await fetch(
            "http://localhost:8080/google/auth",
            {
                method: "GET",
                redirect: "follow"
            }
        );

        const redirectURL: string = await response.json();
        window.location.replace(redirectURL);
    };

    const handleLogout = (): void => {
        setToken(null);
        navigate("/");
    };

    const value: AppContextDataType = {
        token,
        setToken,
        onLogin: handleLogin,
        onLogout: handleLogout
    };

    return (
        <AuthContext.Provider value={value}>{children}</AuthContext.Provider>
    );
};

export default AuthProvider;
