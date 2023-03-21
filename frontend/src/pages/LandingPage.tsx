import type { ReactElement } from "react";
import { useEffect } from "react";
import { useNavigate, useSearchParams } from "react-router-dom";
import "../App.css";
import Navbar from "../components/Navbar";
import { useAuth } from "../context/AuthContext";
import type AppContextDataType from "../context/AuthContextDataType";

const LandingPage = (): ReactElement => {
    const appContext: AppContextDataType | null = useAuth();
    const [searchParams] = useSearchParams();
    const navigate = useNavigate();

    useEffect(() => {
        const validateToken = async (token: string): Promise<void> => {
            const response = await fetch(
                "http://localhost:8080/login/validate",
                {
                    method: "POST",
                    headers: { Authorization: `Bearer ${token}` }
                }
            );

            if (response.status === 200) {
                navigate("/home");
            } else {
                alert("Error signing you in, please try again.");
            }
        };

        const token: string | null = searchParams.get("token");
        if (token) {
            appContext?.setToken(token);
            validateToken(token);
        }
    }, []);

    return (
        <div className="wrapper">
            <div className="header" />
            <div className="title">
                <span>Schedulii</span>
                <Navbar />
                <button className="loginButton" onClick={appContext?.onLogin}>
                    Login with Google
                </button>
            </div>

            <p>Token: {appContext?.token}</p>

            <div className="footer" />
        </div>
    );
};

export default LandingPage;
